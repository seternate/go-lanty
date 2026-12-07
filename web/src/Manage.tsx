import { LaunchEditor, type LaunchSpecs } from "./LaunchEditor"
import { useEffect, useRef, useState, type FormEvent } from "react"
import {
  ArrowLeft,
  Boxes,
  Check,
  ChevronRight,
  FileArchive,
  FolderOpen,
  Gamepad2,
  HardDrive,
  ImagePlus,
  Library,
  Plus,
  RefreshCw,
  Search,
  Server,
  Trash2,
  Upload,
  Users,
} from "lucide-react"

type Game = {
  slug: string
  name: string
  iconHash: string
  blobHash?: string
  installedFileSize: number
  detectionHints: { filePaths: string[]; folderPaths: string[] }
  capabilities?: { joiningMultiplayer?: boolean; hostingServer?: boolean }
  launchSpecs: LaunchSpecs
}

type Draft = {
  slug: string
  name: string
  blobFileSize: number
  iconFileSize: number
  hasIcon: boolean
  hasBlob: boolean
  files: string
  folders: string
  launch: LaunchSpecs
}

type Section = "games" | "users" | "dependencies"
type SaveProgress = {
  phase: "metadata" | "uploading" | "processing" | "finalizing"
  label: string
  loaded: number
  total: number
  percent: number | null
  step: number
  stepCount: number
}

const empty = (): Draft => ({
  slug: "",
  name: "",
  blobFileSize: 0,
  iconFileSize: 0,
  hasIcon: false,
  hasBlob: false,
  files: "",
  folders: "",
  launch: { play: { executablePathRelative: "", params: [] } },
})

const api = "/api/v1/games"
const lines = (s: string) => s.split("\n").map(v => v.trim()).filter(Boolean)
const slugPattern = /^[a-z0-9]+(-[a-z0-9]+)*$/
const slugFromName = (name: string) => name
  .normalize("NFKD")
  .replace(/[\u0300-\u036f]/g, "")
  .toLowerCase()
  .replace(/[^a-z0-9]+/g, "-")
  .replace(/^-|-$/g, "")

async function request(url: string, options?: RequestInit) {
  const response = await fetch(url, options)
  if (!response.ok) {
    let message = `${response.status} ${response.statusText}`
    try { const body = await response.json(); message = body.error?.message || message } catch { /* use status */ }
    throw new Error(message)
  }
  return response
}

function uploadRequest(
  url: string,
  body: XMLHttpRequestBodyInit,
  headers: Record<string, string>,
  onProgress: (loaded: number, total: number, percent: number | null) => void,
) {
  return new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open("PUT", url)
    for (const [name, value] of Object.entries(headers)) xhr.setRequestHeader(name, value)
    xhr.upload.addEventListener("progress", event => {
      const total = event.lengthComputable ? event.total : 0
      const percent = event.lengthComputable && total > 0
        ? Math.min(100, Math.floor(event.loaded / total * 100))
        : null
      onProgress(event.loaded, total, percent)
    })
    xhr.addEventListener("load", () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        resolve()
        return
      }
      let message = `${xhr.status} ${xhr.statusText}`
      try {
        const response = JSON.parse(xhr.responseText) as { error?: { message?: string } }
        message = response.error?.message || message
      } catch { /* use status */ }
      reject(new Error(message))
    })
    xhr.addEventListener("error", () => reject(new Error("Network error while uploading the file.")))
    xhr.addEventListener("abort", () => reject(new Error("The upload was interrupted.")))
    xhr.send(body)
  })
}

function draftFrom(game: Game, iconFileSize = 0): Draft {
  return {
    slug: game.slug,
    name: game.name,
    blobFileSize: game.installedFileSize ?? 0,
    iconFileSize,
    hasIcon: Boolean(game.iconHash),
    hasBlob: Boolean(game.blobHash),
    files: (game.detectionHints?.filePaths ?? []).join("\n"),
    folders: (game.detectionHints?.folderPaths ?? []).join("\n"),
    launch: {
      ...(game.launchSpecs ?? {}),
      play: game.launchSpecs?.play ?? { executablePathRelative: "", params: [] },
    },
  }
}

function formatBytes(size: number) {
  if (!Number.isFinite(size) || size <= 0) return "—"
  if (size < 1000) return `${size.toLocaleString()} B`
  const units = ["kB", "MB", "GB", "TB"]
  let value = size / 1000
  let unit = units[0]
  for (let i = 1; value >= 1000 && i < units.length; i++) {
    value /= 1000
    unit = units[i]
  }
  return `${value.toLocaleString(undefined, { maximumFractionDigits: 1 })} ${unit}`
}

function formatProgressBytes(size: number) {
  return size > 0 ? formatBytes(size) : "0 B"
}

function modeLabels(game: Game) {
  return [
    "Play",
    ...(game.capabilities?.joiningMultiplayer ? ["Join"] : []),
    ...(game.capabilities?.hostingServer ? ["Host"] : []),
  ]
}

function GameIcon({ game, size = "large" }: { game?: Pick<Game, "slug" | "iconHash">; size?: "large" | "small" }) {
  return <span className={`game-art ${size}`}>
    {game?.iconHash ? <img src={`${api}/${encodeURIComponent(game.slug)}/icon?v=${encodeURIComponent(game.iconHash)}`} alt=""/> : <Gamepad2 size={size === "large" ? 25 : 20}/>}
  </span>
}

export function Manage({ onUploadActivityChange }: { onUploadActivityChange?: (active: boolean) => void }) {
  const [games, setGames] = useState<Game[]>([])
  const [draft, setDraft] = useState<Draft | null>(null)
  const [isNew, setIsNew] = useState(false)
  const [slugManuallyEdited, setSlugManuallyEdited] = useState(false)
  const [selectedSlug, setSelectedSlug] = useState<string | null>(null)
  const [section, setSection] = useState<Section>("games")
  const [query, setQuery] = useState("")
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deleteSlugConfirmation, setDeleteSlugConfirmation] = useState("")
  const [error, setError] = useState("")
  const [notice, setNotice] = useState("")
  const [icon, setIcon] = useState<File | null>(null)
  const [iconPreview, setIconPreview] = useState("")
  const [blob, setBlob] = useState<File | null>(null)
  const [folder, setFolder] = useState<File[] | null>(null)
  const [fileKey, setFileKey] = useState(0)
  const [saveProgress, setSaveProgress] = useState<SaveProgress | null>(null)
  const uploadDialogRef = useRef<HTMLElement | null>(null)
  const uploadDialogOpen = saveProgress !== null

  useEffect(() => {
    if (!icon) {
      setIconPreview("")
      return
    }
    const preview = URL.createObjectURL(icon)
    setIconPreview(preview)
    return () => URL.revokeObjectURL(preview)
  }, [icon])

  async function refresh() {
    const data = await (await request(api)).json()
    setGames(data ?? [])
  }

  useEffect(() => { refresh().catch(e => setError(e.message)).finally(() => setLoading(false)) }, [])

  useEffect(() => {
    if (!deleteDialogOpen) return
    const closeOnEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !busy) {
        setDeleteDialogOpen(false)
        setDeleteSlugConfirmation("")
      }
    }
    window.addEventListener("keydown", closeOnEscape)
    return () => window.removeEventListener("keydown", closeOnEscape)
  }, [deleteDialogOpen, busy])

  useEffect(() => {
    if (!uploadDialogOpen) return
    const previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const previousOverflow = document.body.style.overflow
    const keepFocusInDialog = (event: KeyboardEvent) => {
      if (event.key === "Tab") {
        event.preventDefault()
        uploadDialogRef.current?.focus()
      }
    }
    const warnBeforeLeaving = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = ""
    }
    uploadDialogRef.current?.focus()
    document.body.style.overflow = "hidden"
    document.addEventListener("keydown", keepFocusInDialog, true)
    window.addEventListener("beforeunload", warnBeforeLeaving)
    return () => {
      document.removeEventListener("keydown", keepFocusInDialog, true)
      window.removeEventListener("beforeunload", warnBeforeLeaving)
      document.body.style.overflow = previousOverflow
      previousFocus?.focus()
    }
  }, [uploadDialogOpen])

  function newGame() {
    setDraft(empty())
    setIsNew(true)
    setSlugManuallyEdited(false)
    setSelectedSlug(null)
    setIcon(null)
    setBlob(null)
    setFolder(null)
    setFileKey(v => v + 1)
    setSection("games")
    setError("")
    setNotice("")
  }

  async function select(slug: string) {
    setBusy(true)
    setError("")
    setNotice("")
    try {
      const game: Game = await (await request(`${api}/${encodeURIComponent(slug)}`)).json()
      const iconFileSize = game.iconHash ? await getAssetSize(slug, "icon").catch(() => 0) : 0
      setDraft(draftFrom(game, iconFileSize))
      setIsNew(false)
      setSelectedSlug(slug)
      setIcon(null)
      setBlob(null)
      setFolder(null)
      setFileKey(v => v + 1)
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  function backToLibrary() {
    setDraft(null)
    setIsNew(false)
    setSelectedSlug(null)
    setIcon(null)
    setBlob(null)
    setFolder(null)
    setError("")
    setNotice("")
  }

  async function upload(
    slug: string,
    role: string,
    file: File,
    onUploadProgress: (loaded: number, total: number, percent: number | null) => void,
  ) {
    await uploadRequest(
      `${api}/${encodeURIComponent(slug)}/${role}`,
      file,
      { "Content-Type": file.type || "application/octet-stream" },
      onUploadProgress,
    )
  }

  async function uploadFolder(
    slug: string,
    files: File[],
    onUploadProgress: (loaded: number, total: number, percent: number | null) => void,
  ) {
    const form = new FormData()
    let fileCount = 0
    for (const file of files) {
      const path = file.webkitRelativePath.split("/").slice(1).join("/")
      if (!path) throw new Error("The selected folder did not include relative file paths. Try choosing it again.")
      form.append(`file:${encodeURIComponent(path)}`, file, file.name)
      fileCount++
    }
    if (!fileCount) throw new Error("Choose a folder that contains at least one file.")
    await uploadRequest(`${api}/${encodeURIComponent(slug)}/blob`, form, {}, onUploadProgress)
  }

  function chooseIcon(file: File | null, input: HTMLInputElement) {
    if (file && file.size === 0) {
      setError("The game icon file cannot be empty.")
      input.value = ""
      return
    }
    if (file && !/\.(png|jpe?g)$/i.test(file.name)) {
      setError("Choose a PNG or JPEG/JPG image for the game icon.")
      input.value = ""
      return
    }
    setError("")
    setIcon(file)
  }

  function chooseBlob(file: File | null, input: HTMLInputElement) {
    if (file && file.size === 0) {
      setError("The ZIP archive cannot be empty.")
      input.value = ""
      return
    }
    if (file && !/\.zip$/i.test(file.name)) {
      setError("Choose a ZIP archive for the game files.")
      input.value = ""
      return
    }
    setError("")
    setBlob(file)
    setFolder(null)
    input.value = ""
  }

  function chooseFolder(files: File[], input: HTMLInputElement) {
    if (!files.length) {
      setError("Choose a folder that contains at least one file.")
      input.value = ""
      return
    }
    if (files.some(file => !file.webkitRelativePath.includes("/"))) {
      setError("This browser did not provide folder-relative paths. Try a browser that supports folder selection.")
      input.value = ""
      return
    }
    setError("")
    setFolder(files)
    setBlob(null)
    input.value = ""
  }

  async function checkSlugAvailable(slug: string) {
    const existing = await fetch(`${api}/${encodeURIComponent(slug)}`)
    if (existing.ok) throw new Error("A game with this slug already exists. Choose another slug.")
    if (existing.status !== 404) throw new Error("Could not check whether this slug is available.")
  }

  async function save(event: FormEvent) {
    event.preventDefault()
    if (!draft) return

    const slug = draft.slug.trim()
    const name = draft.name.trim()
    const currentSlug = selectedSlug ?? slug
    const creating = isNew
    const play = draft.launch.play
    if (!name) { setError("Game name is required."); return }
    if (!slugPattern.test(slug)) { setError("Use lowercase letters, numbers and hyphens for the slug."); return }
    if (!icon && !draft.hasIcon) { setError("Upload a PNG or JPEG/JPG game icon before saving."); return }
    if (!blob && !folder && !draft.hasBlob) { setError("Choose a ZIP archive or a folder with the game files before saving."); return }
    if (!play?.executablePathRelative?.trim()) { setError("Add the Play mode executable path before saving."); return }

    setError("")
    setNotice("")
    setBusy(true)
    const uploadCount = Number(Boolean(icon)) + Number(Boolean(blob)) + Number(Boolean(folder))
    if (uploadCount > 0) onUploadActivityChange?.(true)
    setSaveProgress(uploadCount > 0 ? {
      phase: "metadata",
      label: "Saving game details before uploading files…",
      loaded: 0,
      total: 0,
      percent: null,
      step: 0,
      stepCount: uploadCount,
    } : null)
    let saved = false
    let uploadStep = 0
    const reportAssetProgress = (
      step: number,
      fileName: string,
      phase: "uploading" | "processing",
      loaded: number,
      total: number,
      percent: number | null,
    ) => {
      const label = phase === "processing"
        ? `Upload sent · waiting for the server to save ${fileName}…`
        : `Uploading ${fileName}…`
      setSaveProgress({ phase, label, loaded, total, percent, step, stepCount: uploadCount })
    }
    try {
      if (isNew || slug !== currentSlug) await checkSlugAvailable(slug)
      const launchSpecs = {
        ...draft.launch,
        play: { ...play, executablePathRelative: play.executablePathRelative.trim() },
      }
      await request(`${api}/${encodeURIComponent(currentSlug)}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          slug,
          name,
          detectionHints: { filePaths: lines(draft.files), folderPaths: lines(draft.folders) },
          launchSpecs,
        }),
      })
      saved = true
      setIsNew(false)
      setSelectedSlug(slug)

      if (icon) {
        const step = ++uploadStep
        reportAssetProgress(step, icon.name, "uploading", 0, icon.size, 0)
        await upload(
          slug,
          "icon",
          icon,
          (loaded, total, percent) => reportAssetProgress(step, icon.name, percent === 100 ? "processing" : "uploading", loaded, total, percent),
        )
        setIcon(null)
        setDraft(d => d && ({ ...d, hasIcon: true, iconFileSize: icon.size }))
      }
      if (blob) {
        const step = ++uploadStep
        reportAssetProgress(step, blob.name, "uploading", 0, blob.size, 0)
        await upload(
          slug,
          "blob",
          blob,
          (loaded, total, percent) => reportAssetProgress(step, blob.name, percent === 100 ? "processing" : "uploading", loaded, total, percent),
        )
        setBlob(null)
        setDraft(d => d && ({ ...d, hasBlob: true, blobFileSize: blob.size }))
      }
      if (folder) {
        const step = ++uploadStep
        const folderName = `${folder[0]?.webkitRelativePath.split("/")[0] || "game folder"} (${folder.length.toLocaleString()} files)`
        reportAssetProgress(step, folderName, "uploading", 0, 0, null)
        await uploadFolder(
          slug,
          folder,
          (loaded, total, percent) => reportAssetProgress(step, folderName, percent === 100 ? "processing" : "uploading", loaded, total, percent),
        )
        setDraft(d => d && ({ ...d, hasBlob: true }))
      }

      setFileKey(v => v + 1)
      if (uploadCount > 0) {
        setSaveProgress(current => current && ({ ...current, phase: "finalizing", label: "Refreshing the game library…", loaded: 0, total: 0, percent: null }))
      }
      await refresh()
      const updated: Game = await (await request(`${api}/${encodeURIComponent(slug)}`)).json()
      const updatedDraft = draftFrom(updated, icon?.size ?? draft.iconFileSize)
      updatedDraft.blobFileSize = blob?.size ?? updated.installedFileSize
      setFolder(null)
      if (creating) {
        backToLibrary()
        setNotice("Game created successfully.")
      } else {
        setDraft(updatedDraft)
        setNotice("Game saved successfully.")
      }
    } catch (e) {
      setError(`${saved ? "Metadata saved, but a file upload or refresh failed: " : ""}${(e as Error).message}`)
      if (saved) refresh().catch(() => {})
    } finally {
      setSaveProgress(null)
      setBusy(false)
      if (uploadCount > 0) onUploadActivityChange?.(false)
    }
  }

  function openDeleteDialog() {
    setDeleteSlugConfirmation("")
    setError("")
    setNotice("")
    setDeleteDialogOpen(true)
  }

  function closeDeleteDialog() {
    if (busy) return
    setDeleteDialogOpen(false)
    setDeleteSlugConfirmation("")
  }

  async function remove() {
    if (!draft || !selectedSlug || deleteSlugConfirmation.trim() !== selectedSlug) return
    setBusy(true)
    setError("")
    try {
      await request(`${api}/${encodeURIComponent(selectedSlug)}`, { method: "DELETE" })
      setDeleteDialogOpen(false)
      setDeleteSlugConfirmation("")
      setDraft(null)
      setSelectedSlug(null)
      await refresh()
      setNotice("Game deleted.")
    } catch (e) {
      setError((e as Error).message)
      setDeleteDialogOpen(false)
      setDeleteSlugConfirmation("")
    } finally {
      setBusy(false)
    }
  }

  const filtered = games
    .filter(g => `${g.name} ${g.slug}`.toLowerCase().includes(query.toLowerCase()))
    .sort((a, b) => a.name.localeCompare(b.name))
  const folderDataSize = folder?.reduce((size, file) => size + file.size, 0) ?? 0
  const selectedFolderName = folder?.[0]?.webkitRelativePath.split("/")[0]
  const totalSize = games.reduce((total, game) => total + (game.installedFileSize ?? 0), 0)
  const totalJoinModes = games.filter(game => game.capabilities?.joiningMultiplayer).length
  const totalHostModes = games.filter(game => game.capabilities?.hostingServer).length
  const set = (key: keyof Draft, value: string | number | boolean) => setDraft(d => d && ({ ...d, [key]: value }))
  const setName = (name: string) => setDraft(d => d && ({
    ...d,
    name,
    slug: isNew && !slugManuallyEdited ? slugFromName(name) : d.slug,
  }))

  const nav = [
    { id: "games" as const, label: "Game library", icon: Library },
    { id: "dependencies" as const, label: "Game dependencies", icon: Boxes, soon: true },
    { id: "users" as const, label: "Users", icon: Users, soon: true },
  ]

  return <div className="management-shell">
    <header className="management-topbar">
      <div className="management-topbar-inner">
        <a className="brand" href="/" aria-label="Lanty home"><span className="brand-mark"><Gamepad2 size={21}/></span><span>lanty<span className="brand-dot">.</span></span></a>
        <div className="topbar-divider"/>
        <span className="topbar-context">Console</span>
        <a className="back-link" href="/"><ArrowLeft size={15}/> Back to home</a>
      </div>
    </header>

    <div className="management-layout">
      <aside className="management-sidebar" aria-label="Console navigation">
        <div className="sidebar-heading"><span>SERVER CONSOLE</span><span className="sidebar-server-mark"><Server size={14}/></span></div>
        <nav className="management-nav">
          <span className="nav-group-label">WORKSPACE</span>
          {nav.map(item => {
            const Icon = item.icon
            return <button key={item.id} className={`management-nav-item ${section === item.id ? "active" : ""}`} onClick={() => { setSection(item.id); setError(""); setNotice("") }}>
              <Icon size={17}/><span>{item.label}</span>{item.soon ? <small>SOON</small> : section === item.id ? <ChevronRight size={15} className="nav-current"/> : null}
            </button>
          })}
        </nav>
      </aside>

      <main className="management-main">
        {(error || notice) && <div className={`alert ${error ? "error" : "success"}`} role={error ? "alert" : "status"}>{error || notice}</div>}

        {section === "games" && (draft ? <>
          <button className="editor-back" type="button" onClick={backToLibrary}><ArrowLeft size={15}/> Back to game library</button>
          <div className="editor-page-heading">
            <GameIcon game={!isNew && selectedSlug ? games.find(g => g.slug === selectedSlug) : undefined}/>
            <div className="editor-page-title"><div className="page-eyebrow">GAME LIBRARY <ChevronRight size={12}/> {isNew ? "NEW GAME" : "CONFIGURATION"}</div><h1>{isNew ? "Add a game" : draft.name}</h1><p>{isNew ? "Add a game and prepare it for your players." : `/${selectedSlug}`}</p></div>
            {!isNew && <button type="button" className="icon-button danger delete-game" onClick={openDeleteDialog} disabled={busy} title="Delete game" aria-label="Delete game"><Trash2 size={17}/></button>}
          </div>
          <section className="editor-card"><form onSubmit={save}>
            <div className="form-section compact-form-section">
              <div className="section-label"><span>01</span><div><h3>Game details</h3><p>Name and library slug.</p></div></div>
              <div className="form-grid">
                <label>Game name <input required value={draft.name} onChange={e => setName(e.target.value)} placeholder="e.g. Counter-Strike"/></label>
                <label>Slug <input required pattern="[a-z0-9]+(-[a-z0-9]+)*" value={draft.slug} onChange={e => { if (isNew) setSlugManuallyEdited(true); set("slug", e.target.value) }} placeholder="e.g. counter-strike"/><small>Suggested from the game name. Editing it keeps your custom slug when the name changes.</small></label>
              </div>
            </div>
            <div className="form-section compact-form-section">
              <div className="section-label"><span>02</span><div><h3>Game files</h3><p>Add an icon and game package.</p></div></div>
              <div className="upload-grid" key={fileKey}>
                <label className="upload-card upload-card-compact upload-card-icon">
                  {iconPreview ? <img className="upload-icon-preview" src={iconPreview} alt="Selected game icon preview"/> : <ImagePlus size={18}/>}
                  <span className="upload-copy"><strong>Game icon</strong><small>{icon ? icon.name : draft.hasIcon ? "Current icon saved" : "Required · PNG or JPEG/JPG"}</small><small className="upload-size">{fileSizeLabel(icon?.size ?? draft.iconFileSize)}</small></span>
                  <span className="upload-action"><Upload size={13}/> Choose image</span>
                  <input type="file" accept=".png,.jpg,.jpeg,image/png,image/jpeg" required={!draft.hasIcon} onChange={e => chooseIcon(e.target.files?.[0] ?? null, e.currentTarget)}/>
                </label>
                <div className="upload-card upload-card-options upload-card-compact">
                  <FileArchive size={18}/>
                  <span className="upload-copy"><strong>Game data</strong><small>{blob ? blob.name : folder ? `${selectedFolderName} · ${folder.length.toLocaleString()} files` : draft.hasBlob ? "Current archive saved" : "Required · ZIP or folder"}</small><small className="upload-size">{folder ? `${formatBytes(folderDataSize)} · packaged as ZIP` : fileSizeLabel(blob?.size ?? draft.blobFileSize)}</small></span>
                  <div className="upload-options"><label className="upload-choice"><input type="file" accept=".zip,application/zip,application/x-zip-compressed" onChange={e => chooseBlob(e.target.files?.[0] ?? null, e.currentTarget)}/><span><Upload size={13}/> Choose ZIP</span></label><label className="upload-choice"><input type="file" multiple ref={input => input?.setAttribute("webkitdirectory", "")} onChange={e => chooseFolder(Array.from(e.currentTarget.files ?? []), e.currentTarget)}/><span><FolderOpen size={13}/> Choose folder</span></label></div>
                </div>
              </div>
              {!isNew && <div className="download-links"><a href={`${api}/${encodeURIComponent(selectedSlug ?? draft.slug)}/blob`}>Download current game file ↗</a><a href={`${api}/${encodeURIComponent(selectedSlug ?? draft.slug)}/icon`}>View current icon ↗</a></div>}
              <p className="field-note">Selected ZIP archives or folders replace the current game files when you save.</p>
            </div>
            <div className="form-section">
              <div className="section-label"><span>03</span><div><h3>Client configuration</h3><p>Play setup is required. Join and host availability comes from the configured launch modes.</p></div></div>
              <LaunchEditor value={draft.launch} onChange={launch => setDraft(d => d && ({ ...d, launch }))}/>
              <details className="detection-options"><summary>Game detection paths <small>Optional · multiple file and folder paths</small></summary><div className="form-grid"><label>Detection file paths <textarea rows={3} value={draft.files} onChange={e => set("files", e.target.value)} placeholder="One relative path per line"/><small>For example: bin/game.exe</small></label><label>Detection folder paths <textarea rows={3} value={draft.folders} onChange={e => set("folders", e.target.value)} placeholder="One relative path per line"/><small>For example: data</small></label></div></details>
            </div>
            <div className="form-actions"><span>{isNew ? "NEW GAME" : `EDITING / ${draft.slug}`}</span><button className="manage-button primary" disabled={busy}>{busy ? "Saving…" : "Save game"} <Check size={15}/></button></div>
          </form></section>
        </> : <>
          <div className="management-page-heading">
            <div><div className="page-eyebrow">CONSOLE <ChevronRight size={12}/> GAME LIBRARY</div><h1>Game library</h1><p>Browse your games and manage files, launch options and detection settings.</p></div>
            <button className="manage-button primary" onClick={newGame} disabled={busy}><Plus size={17}/> Add game</button>
          </div>

          <div className="library-stats game-library-stats">
            <div><span className="stat-icon"><Library size={17}/></span><span className="stat-copy"><small>LIBRARY SIZE</small><strong>{games.length} <em>games</em></strong></span></div>
            <div><span className="stat-icon"><HardDrive size={17}/></span><span className="stat-copy"><small>TOTAL GAME SIZE</small><strong>{formatBytes(totalSize)}</strong></span></div>
            <div><span className="stat-icon"><Users size={17}/></span><span className="stat-copy"><small>JOIN MODES</small><strong>{totalJoinModes} <em>available</em></strong></span></div>
            <div><span className="stat-icon"><Server size={17}/></span><span className="stat-copy"><small>HOST MODES</small><strong>{totalHostModes} <em>available</em></strong></span></div>
          </div>

          <section className="library-panel">
            <div className="library-toolbar"><div><h2>Available games <span>{games.length}</span></h2><p>Select a game to view or update its configuration.</p></div><label className="search"><Search size={16}/><input placeholder="Search games" value={query} onChange={e => setQuery(e.target.value)}/></label><button className="icon-button refresh-library" title="Refresh library" aria-label="Refresh library" disabled={loading} onClick={() => { setLoading(true); refresh().catch(e => setError(e.message)).finally(() => setLoading(false)) }}><RefreshCw size={16}/></button></div>
            <div className="game-table-head"><span>GAME</span><span>GAME SIZE</span><span>LAUNCH MODES</span><span/></div>
            <div className="game-list" aria-live="polite">
              {loading ? <div className="library-empty"><RefreshCw size={21}/><strong>Loading game library…</strong></div> : filtered.length === 0 ? <div className="library-empty"><Gamepad2 size={24}/><strong>{query ? "No games match your search" : "Your library is empty"}</strong><span>{query ? "Try another title or slug." : "Add your first game to make it available to players."}</span>{!query && <button className="manage-button secondary" onClick={newGame}><Plus size={15}/> Add a game</button>}</div> : filtered.map(game => {
                const modes = modeLabels(game)
                return <button key={game.slug} className="game-row" onClick={() => select(game.slug)} disabled={busy}>
                  <span className="game-row-identity"><GameIcon game={game} size="small"/><span className="game-row-copy"><strong>{game.name}</strong><small>{game.slug}</small></span></span>
                  <span className="game-row-size"><strong>{formatBytes(game.installedFileSize)}</strong><small>game package</small></span>
                  <span className="game-mode-list">{modes.map(mode => <small key={mode} className={`mode-pill ${mode.toLowerCase()}`}>{mode}</small>)}</span>
                  <ChevronRight size={17} className="row-arrow"/>
                </button>
              })}
            </div>
            <footer className="library-footer"><span><span className="server-status-dot"/> Library is synced with this server</span><span>Showing {filtered.length} of {games.length} games</span></footer>
          </section>
        </>)}

        {(section === "users" || section === "dependencies") && <div className="coming-soon-view">
          <button className="editor-back" type="button" onClick={() => setSection("games")}><ArrowLeft size={15}/> Back to game library</button>
          <div className="coming-soon-card"><span className="coming-soon-icon">{section === "users" ? <Users size={25}/> : <Boxes size={25}/>}</span><span className="panel-kicker">CONSOLE AREA</span><h1>{section === "users" ? "User management" : "Game dependencies"}</h1><p>{section === "users" ? "Player accounts and access controls will be managed here." : "Shared runtimes and per-game dependencies will be managed here."}</p><span className="coming-soon-pill">COMING SOON</span><button className="manage-button secondary" onClick={() => setSection("games")}><Library size={15}/> Go to game library</button></div>
        </div>}
      </main>
    </div>
    {saveProgress && <div className="upload-progress-backdrop" role="presentation">
      <section
        ref={uploadDialogRef}
        className="upload-progress-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="upload-progress-title"
        aria-describedby="upload-progress-description"
        tabIndex={-1}
      >
        <div className="upload-progress-icon"><Upload size={21}/></div>
        <span className="upload-progress-kicker">GAME SAVE IN PROGRESS</span>
        <h2 id="upload-progress-title">
          {saveProgress.phase === "metadata" ? "Preparing your game" : saveProgress.phase === "finalizing" ? "Finishing up" : "Uploading game files"}
        </h2>
        <p id="upload-progress-description" aria-live="polite">{saveProgress.label}</p>
        <div className="upload-progress-track">
          <progress className="upload-progress-bar" max={100} value={saveProgress.percent ?? undefined} aria-label="Game file upload progress"/>
          <strong>{saveProgress.percent === null ? "Working…" : `${saveProgress.percent}%`}</strong>
        </div>
        <div className="upload-progress-details">
          <span>{saveProgress.step > 0 ? `FILE ${saveProgress.step} OF ${saveProgress.stepCount}` : "SAVE DETAILS"}</span>
          <span>{saveProgress.total > 0 ? `${formatProgressBytes(saveProgress.loaded)} of ${formatBytes(saveProgress.total)}` : saveProgress.loaded > 0 ? `${formatProgressBytes(saveProgress.loaded)} sent` : "Please keep this page open"}</span>
        </div>
        <p className="upload-progress-note">Leaving this page may interrupt the upload, and it cannot be resumed. Keep this page open until saving finishes.</p>
      </section>
    </div>}
    {deleteDialogOpen && draft && selectedSlug && <div className="delete-dialog-backdrop" role="presentation" onMouseDown={event => { if (event.target === event.currentTarget) closeDeleteDialog() }}>
      <section className="delete-dialog" role="dialog" aria-modal="true" aria-labelledby="delete-dialog-title" aria-describedby="delete-dialog-description">
        <div className="delete-dialog-heading">
          <span className="delete-dialog-icon"><Trash2 size={19}/></span>
          <div><span className="delete-dialog-kicker">DELETE GAME</span><h2 id="delete-dialog-title">Delete {draft.name}?</h2></div>
        </div>
        <p id="delete-dialog-description">This permanently deletes the game and its files. Enter the game slug to confirm.</p>
        <label className="delete-confirm-field">Game slug <code>{selectedSlug}</code>
          <input autoFocus value={deleteSlugConfirmation} onChange={event => setDeleteSlugConfirmation(event.target.value)} placeholder="Enter game slug" autoComplete="off" spellCheck={false}/>
        </label>
        <div className="delete-dialog-actions">
          <button type="button" className="manage-button secondary" onClick={closeDeleteDialog} disabled={busy}>Cancel</button>
          <button type="button" className="manage-button delete-confirm-button" onClick={remove} disabled={busy || deleteSlugConfirmation.trim() !== selectedSlug}>{busy ? "Deleting…" : "Delete game"} <Trash2 size={15}/></button>
        </div>
      </section>
    </div>}
  </div>
}

async function getAssetSize(slug: string, role: "icon" | "blob") {
  const response = await fetch(`${api}/${encodeURIComponent(slug)}/${role}`)
  if (!response.ok) return 0

  const contentLength = response.headers.get("Content-Length")
  if (contentLength !== null) {
    const size = Number(contentLength)
    if (Number.isFinite(size) && size >= 0) {
      await response.body?.cancel().catch(() => {})
      return size
    }
  }
  return (await response.blob()).size
}

function fileSizeLabel(size: number) {
  return Number.isFinite(size) && size > 0 ? formatBytes(size) : "Not uploaded"
}
