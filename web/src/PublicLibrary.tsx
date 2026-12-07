import { useEffect, useState } from "react"
import { Download, FileArchive, Gamepad2, RefreshCw, Search, Terminal } from "lucide-react"
import { LaunchBuilder } from "./LaunchBuilder"

type CatalogGame = {
  slug: string
  name: string
  iconHash?: string
  installedFileSize: number
  capabilities?: { joiningMultiplayer?: boolean; hostingServer?: boolean }
}

const api = "/api/v1/games"

function formatBytes(size: number) {
  if (!Number.isFinite(size) || size <= 0) return "Size unavailable"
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

export function PublicLibrary() {
  const [games, setGames] = useState<CatalogGame[]>([])
  const [query, setQuery] = useState("")
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState("")
  const [reloadKey, setReloadKey] = useState(0)
  const [builderGame, setBuilderGame] = useState<CatalogGame | null>(null)

  useEffect(() => {
    let active = true
    setLoading(true)
    setError("")
    fetch(api)
      .then(async response => {
        if (!response.ok) throw new Error(`${response.status} ${response.statusText}`)
        return response.json()
      })
      .then((data: CatalogGame[]) => { if (active) setGames(data ?? []) })
      .catch((reason: Error) => { if (active) setError(reason.message || "Could not load the game library.") })
      .finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [reloadKey])

  const filtered = games
    .filter(game => game.name.toLowerCase().includes(query.trim().toLowerCase()))
    .sort((a, b) => a.name.localeCompare(b.name))

  return <main className="public-library wrap">
    <div className="public-library-heading">
      <div>
        <div className="eyebrow"><span className="eyebrow-line"/> PUBLIC GAME LIBRARY</div>
        <h1>Browse games.</h1>
        <p>Find a game you want to play and download it from this server.</p>
      </div>
      <label className="public-library-search"><Search size={16}/><span className="sr-only">Search games</span><input value={query} onChange={event => setQuery(event.target.value)} placeholder="Search games"/></label>
    </div>

    <div className="public-library-toolbar"><span>{loading ? "Loading games…" : `${filtered.length} of ${games.length} games`}</span><span>AVAILABLE GAMES</span></div>

    {loading ? <div className="public-library-state" role="status"><RefreshCw size={20}/><strong>Loading the game library…</strong></div>
      : error ? <div className="public-library-state error" role="alert"><strong>Couldn’t load games.</strong><span>{error}</span><button type="button" onClick={() => setReloadKey(key => key + 1)}>Try again</button></div>
      : filtered.length === 0 ? <div className="public-library-state"><Gamepad2 size={24}/><strong>{games.length === 0 ? "No games are available yet" : "No games match your search"}</strong><span>{games.length === 0 ? "Games published by the server will appear here." : "Try another game name."}</span></div>
      : <div className="public-game-grid">{filtered.map(game => {
        const hasPackage = game.installedFileSize > 0
        return <article className="public-game-card" key={game.slug}>
          <button type="button" className="public-build-button" onClick={() => setBuilderGame(game)} aria-label={`Build command for ${game.name}`} title="Build command"><Terminal size={16}/></button>
          <div className="public-game-card-heading">
            <span className="public-game-art">{game.iconHash ? <img src={`${api}/${encodeURIComponent(game.slug)}/icon?v=${encodeURIComponent(game.iconHash)}`} alt="" loading="lazy"/> : <Gamepad2 size={25}/>}</span>
            <div className="public-game-copy">
              <strong>{game.name}</strong>
            </div>
          </div>
          <div className="public-game-meta">
            <span className="public-game-size"><FileArchive size={15}/>{formatBytes(game.installedFileSize)}</span>
            <div className="public-game-modes">
              {game.capabilities?.joiningMultiplayer && <small className="mode-pill join">JOIN</small>}
              {game.capabilities?.hostingServer && <small className="mode-pill host">HOST</small>}
            </div>
          </div>
          <div className="public-game-actions">
            {hasPackage
              ? <a className="public-download-button" href={`${api}/${encodeURIComponent(game.slug)}/blob`} download={`${game.slug}.zip`}><Download size={16}/> Download game</a>
              : <span className="public-download-button unavailable">Coming soon</span>}
          </div>
        </article>
      })}</div>}

    {builderGame && <LaunchBuilder game={builderGame} onClose={() => setBuilderGame(null)}/>}
  </main>
}
