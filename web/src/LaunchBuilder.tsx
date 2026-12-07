import { useEffect, useRef, useState } from "react"
import { Check, Copy, Gamepad2, Terminal, X } from "lucide-react"

type LaunchMode = "play" | "join" | "host"
type LaunchOption = { value: string; label: string }
type LaunchParam = {
  type: "flag" | "string" | "int" | "float" | "enum"
  name: string
  description?: string | null
  argument?: string | null
  defaultValue?: string | null
  enumValues: LaunchOption[] | null
  required: boolean
  enabled: boolean
  argumentSeparator?: string | null
  valueSeparator?: string | null
  category?: string | null
  floatPrecision: number | null
  minInt: number | null
  maxInt: number | null
  minFloat: number | null
  maxFloat: number | null
}
type LaunchSpec = { executablePathRelative: string; params: LaunchParam[] | null }
type CatalogGame = {
  slug: string
  name: string
  capabilities?: { joiningMultiplayer?: boolean; hostingServer?: boolean }
}
type UserOption = { ip: string; name: string }
type ParamValue = { enabled: boolean; value: string }

const modeLabels: Record<LaunchMode, string> = { play: "Play", join: "Join", host: "Host" }

function initialValues(spec: LaunchSpec): ParamValue[] {
  return (spec.params ?? []).map(param => ({
    enabled: param.required || param.enabled,
    value: param.defaultValue ?? "",
  }))
}

function shellQuote(value: string) {
  if (/^[a-zA-Z0-9_./:=,+@%\-]+$/.test(value)) return value
  return `'${value.replace(/'/g, "'\\''")}'`
}

function commandFor(spec: LaunchSpec, values: ParamValue[]) {
  const relativeExecutable = spec.executablePathRelative.trim().replace(/\\/g, "/")
  const executablePath = relativeExecutable.startsWith("./") ? relativeExecutable : `./${relativeExecutable}`
  const executable = relativeExecutable ? shellQuote(executablePath) : ""
  const params = spec.params ?? []
  const output: string[] = []
  const separators: (string | null)[] = []
  params.forEach((param, index) => {
    const state = values[index]
    if (!state?.enabled) return
    const argument = param.argument ? shellQuote(param.argument) : ""
    if (param.type === "flag") {
      if (argument) {
        output.push(argument)
        separators.push(param.argumentSeparator ?? null)
      }
      return
    }
    const value = state.value
    if (!value) return
    output.push(`${argument}${argument ? (param.valueSeparator ?? " ") : ""}${shellQuote(value)}`)
    separators.push(param.argumentSeparator ?? null)
  })
  const argumentsText = output.reduce((result, part, index) => {
    if (index === 0) return part
    const separator = separators[index - 1]
    return `${result}${separator == null ? " " : separator}${part}`
  }, "")
  return [executable, argumentsText].filter(Boolean).join(" ")
}

function validationMessage(param: LaunchParam, state: ParamValue, mode: LaunchMode) {
  if (!state.enabled) return ""
  const value = state.value.trim()
  if (param.type === "flag") return ""
  if (!value) return param.required ? "This parameter is required." : "Enter a value or turn this parameter off."
  if (param.type === "int") {
    if (!/^-?\d+$/.test(value)) return "Enter a whole number."
    const parsed = Number(value)
    if (param.minInt != null && parsed < param.minInt) return `Use ${param.minInt} or higher.`
    if (param.maxInt != null && parsed > param.maxInt) return `Use ${param.maxInt} or lower.`
  }
  if (param.type === "float") {
    const parsed = Number(value)
    if (!Number.isFinite(parsed)) return "Enter a valid number."
    if (param.minFloat != null && parsed < param.minFloat) return `Use ${param.minFloat} or higher.`
    if (param.maxFloat != null && parsed > param.maxFloat) return `Use ${param.maxFloat} or lower.`
  }
  if (param.type === "enum" && !(mode === "join" && param.name === "Connect" && !(param.enumValues ?? []).length)) {
    if (!(param.enumValues ?? []).some(option => option.value === value)) return "Choose one of the available options."
  }
  return ""
}

export function LaunchBuilder({ game, onClose }: { game: CatalogGame; onClose: () => void }) {
  const [specs, setSpecs] = useState<Partial<Record<LaunchMode, LaunchSpec>>>({})
  const [paramValues, setParamValues] = useState<Partial<Record<LaunchMode, ParamValue[]>>>({})
  const [users, setUsers] = useState<UserOption[]>([])
  const [mode, setMode] = useState<LaunchMode>("play")
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState("")
  const [copied, setCopied] = useState(false)
  const requestId = useRef(0)
  const commandRef = useRef<HTMLTextAreaElement>(null)
  const closeButtonRef = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    const currentRequest = ++requestId.current
    let mounted = true
    const modes: LaunchMode[] = [
      "play",
      ...(game.capabilities?.joiningMultiplayer ? ["join" as const] : []),
      ...(game.capabilities?.hostingServer ? ["host" as const] : []),
    ]
    setLoading(true)
    setError("")
    setSpecs({})
    setParamValues({})
    setUsers([])
    setCopied(false)

    Promise.all(modes.map(async launchMode => {
      try {
        const response = await fetch(`/api/v1/games/${encodeURIComponent(game.slug)}/launch-specs/${launchMode}`)
        if (!response.ok) return { mode: launchMode, spec: null as LaunchSpec | null, status: response.status }
        return { mode: launchMode, spec: await response.json() as LaunchSpec, status: response.status }
      } catch {
        return { mode: launchMode, spec: null as LaunchSpec | null, status: 0 }
      }
    })).then(results => {
      if (!mounted || currentRequest !== requestId.current) return
      const loaded = Object.fromEntries(results.filter(result => result.spec).map(result => [result.mode, result.spec])) as Partial<Record<LaunchMode, LaunchSpec>>
      const values = Object.fromEntries(Object.entries(loaded).map(([key, spec]) => [key, initialValues(spec!)])) as Partial<Record<LaunchMode, ParamValue[]>>
      setSpecs(loaded)
      setParamValues(values)
      const firstMode = (["play", "join", "host"] as LaunchMode[]).find(candidate => loaded[candidate])
      if (firstMode) setMode(firstMode)
      if (!Object.keys(loaded).length) {
        const hadServerError = results.some(result => result.status !== 404)
        setError(hadServerError ? "The launch configuration couldn’t be loaded. Try again in a moment." : "This game doesn’t have a launch configuration yet.")
      }
      setLoading(false)
    })

    if (game.capabilities?.joiningMultiplayer) {
      fetch("/api/v1/users").then(response => response.ok ? response.json() : []).then((data: UserOption[]) => {
        if (mounted && currentRequest === requestId.current) setUsers(Array.isArray(data) ? data : [])
      }).catch(() => undefined)
    }
    return () => { mounted = false }
  }, [game])

  useEffect(() => {
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = "hidden"
    closeButtonRef.current?.focus()
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onClose()
        return
      }
      if (event.key !== "Tab") return
      const focusable = document.querySelectorAll<HTMLElement>(
        ".launch-builder-panel a[href], .launch-builder-panel button:not(:disabled), .launch-builder-panel textarea:not(:disabled), .launch-builder-panel input:not(:disabled), .launch-builder-panel select:not(:disabled)",
      )
      if (!focusable.length) return
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first.focus()
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => {
      document.body.style.overflow = previousOverflow
      window.removeEventListener("keydown", onKeyDown)
    }
  }, [onClose])

  const spec = specs[mode]
  const params = spec?.params ?? []
  const values = paramValues[mode] ?? []
  const output = spec ? commandFor(spec, values) : ""
  const canCopy = params.every((param, index) => {
    const value = values[index]
    return !value?.enabled || !validationMessage(param, value, mode)
  })

  function updateParam(index: number, patch: Partial<ParamValue>) {
    setCopied(false)
    setError("")
    setParamValues(previous => ({
      ...previous,
      [mode]: (previous[mode] ?? []).map((value, valueIndex) => valueIndex === index ? { ...value, ...patch } : value),
    }))
  }

  function chooseMode(nextMode: LaunchMode) {
    setMode(nextMode)
    setCopied(false)
    setError("")
  }

  async function copyCommand() {
    if (!output || !canCopy) return
    try {
      await navigator.clipboard.writeText(output)
      setCopied(true)
      setError("")
      window.setTimeout(() => setCopied(false), 1800)
    } catch {
      commandRef.current?.focus()
      commandRef.current?.select()
      setError("Clipboard access is unavailable. The arguments are selected so you can copy them manually.")
    }
  }

  function renderControl(param: LaunchParam, index: number, state: ParamValue) {
    if (!state.enabled) return <p className="launch-builder-disabled-note">This parameter won’t be included in the command.</p>
    if (param.type === "flag") return <div className="launch-builder-flag"><Check size={16}/><span>This flag will be included.</span></div>
    if (param.type === "enum" && mode === "join" && param.name === "Connect" && !(param.enumValues ?? []).length) {
      return <>
        <input className="launch-builder-input" type="text" list={`launch-users-${game.slug}`} value={state.value} onChange={event => updateParam(index, { value: event.target.value })} placeholder="Enter a player address" aria-label={param.name}/>
        <datalist id={`launch-users-${game.slug}`}>{users.map(user => <option key={user.ip} value={user.ip} label={user.name}/>)}</datalist>
        {users.length > 0 && <small className="launch-builder-helper">Suggestions show players registered on this server.</small>}
      </>
    }
    if (param.type === "enum") return <select className="launch-builder-input" value={state.value} onChange={event => updateParam(index, { value: event.target.value })} aria-label={param.name}>
      <option value="" disabled>Select an option</option>
      {(param.enumValues ?? []).map(option => <option key={option.value} value={option.value}>{option.label}</option>)}
    </select>
    const inputType = param.type === "int" || param.type === "float" ? "number" : "text"
    const stepValue = param.type === "int" ? "1" : param.type === "float" ? "any" : undefined
    return <input className="launch-builder-input" type={inputType} step={stepValue} min={param.type === "int" ? param.minInt ?? undefined : param.minFloat ?? undefined} max={param.type === "int" ? param.maxInt ?? undefined : param.maxFloat ?? undefined} value={state.value} onChange={event => updateParam(index, { value: event.target.value })} placeholder={param.type === "string" ? "Enter a value" : undefined} aria-label={param.name}/>
  }

  return <div className="launch-builder-backdrop" onClick={event => { if (event.target === event.currentTarget) onClose() }}>
    <section className="launch-builder-panel" role="dialog" aria-modal="true" aria-label={`Build launch command for ${game.name}`}>
    <header className="launch-builder-header">
      <span className="launch-builder-icon"><Terminal size={17}/></span>
      <div><small>COMMAND BUILDER</small><strong>{game.name}</strong></div>
      <button ref={closeButtonRef} type="button" className="launch-builder-close" aria-label="Close command builder" onClick={onClose}><X size={17}/></button>
    </header>

    {loading ? <div className="launch-builder-loading" role="status"><span className="launch-builder-spinner"/><strong>Loading game settings…</strong></div>
      : error && !spec ? <div className="launch-builder-error" role="alert"><Gamepad2 size={21}/><strong>Can’t build a command</strong><span>{error}</span></div>
      : spec ? <>
        <div className="launch-builder-content">
          <div className="launch-builder-mode-row">
            <span>LAUNCH MODE</span>
            <div className="launch-builder-mode-tabs" role="tablist" aria-label="Launch mode">
              {(["play", "join", "host"] as LaunchMode[]).filter(candidate => specs[candidate]).map(candidate => <button type="button" role="tab" aria-selected={candidate === mode} className={candidate === mode ? "active" : ""} key={candidate} onClick={() => chooseMode(candidate)}>{modeLabels[candidate]}</button>)}
            </div>
          </div>

          {error && <p className="launch-builder-inline-error" role="status">{error}</p>}

          {params.length ? <div className="launch-builder-param-list">
            {params.map((param, index) => {
              const state = values[index] ?? { enabled: param.required || param.enabled, value: param.defaultValue ?? "" }
              const message = state.enabled ? validationMessage(param, state, mode) : ""
              return <article className="launch-builder-param" key={`${param.name}-${index}`}>
                <div className="launch-builder-param-head">
                  <div className="launch-builder-param-title">
                    <small>{param.category == null ? `PARAMETER ${String(index + 1).padStart(2, "0")}` : param.category}</small>
                    <h2>{param.name}{param.required && <span className="launch-builder-required">REQUIRED</span>}</h2>
                  </div>
                  {!param.required && <label className="launch-builder-include"><input type="checkbox" checked={state.enabled} onChange={event => updateParam(index, { enabled: event.target.checked })}/><span>Include</span></label>}
                </div>
                {param.description != null && <p className="launch-builder-description">{param.description}</p>}
                <label className="launch-builder-field">{param.type === "flag" ? "Flag" : param.type === "enum" ? "Choose a value" : "Value"}
                  {renderControl(param, index, state)}
                  {param.type === "int" && (param.minInt != null || param.maxInt != null) && <small className="launch-builder-helper">Range: {param.minInt ?? "any"} to {param.maxInt ?? "any"}</small>}
                  {param.type === "float" && (param.minFloat != null || param.maxFloat != null) && <small className="launch-builder-helper">Range: {param.minFloat ?? "any"} to {param.maxFloat ?? "any"}</small>}
                  {message && <small className="launch-builder-validation" role="alert">{message}</small>}
                </label>
              </article>
            })}
          </div> : <div className="launch-builder-empty"><span className="launch-builder-finished-icon"><Check size={18}/></span><div><strong>No extra settings</strong><span>This mode doesn’t add any command line arguments.</span></div></div>}

          {!canCopy && <p className="launch-builder-copy-note">Complete required values or turn off optional settings with missing values before copying.</p>}
          {!params.length && <p className="launch-builder-copy-note">No extra arguments are configured; the command still includes the executable.</p>}
        </div>

        <footer className="launch-builder-output">
          <div className="launch-builder-output-heading"><span>LIVE COMMAND PREVIEW</span><small>{spec.executablePathRelative}</small></div>
          <textarea ref={commandRef} value={output} readOnly aria-label="Generated command" placeholder="Executable path unavailable" onFocus={event => event.currentTarget.select()}/>
          <button type="button" className="launch-builder-copy" onClick={copyCommand} disabled={!output || !canCopy}>{copied ? <Check size={15}/> : <Copy size={15}/>} {copied ? "Copied" : "Copy command"}</button>
        </footer>
      </> : null}
    </section>
  </div>
}
