import React from "react"
import { createRoot } from "react-dom/client"
import { ArrowDownRight, Box, Cable, ChevronDown, Gamepad2, Github, MonitorDown, MoveUpRight } from "lucide-react"
import { Button } from "@/components/ui/button"
import "./index.css"
import { Manage } from "./Manage"
import { PublicLibrary } from "./PublicLibrary"

function SiteHeader() {
  return <header className="header wrap">
    <a className="brand" href="/" aria-label="Lanty home"><span className="brand-mark"><Gamepad2 size={21} strokeWidth={2.3}/></span><span>lanty<span className="brand-dot">.</span></span></a>
    <div className="site-nav-actions">
      <a className="console-nav-link" href="/#console">Console <MoveUpRight size={13}/></a>
      <a className="console-nav-link" href="/docs/index.html">Documentation <MoveUpRight size={13}/></a>
      <details className="github-nav">
        <summary><Github size={15}/> GitHub <ChevronDown size={13}/></summary>
        <div className="github-nav-menu">
          <a href="https://github.com/seternate/go-lanty" target="_blank" rel="noreferrer noopener">go-lanty <MoveUpRight size={13}/></a>
          <a href="https://github.com/seternate/go-lanty-client" target="_blank" rel="noreferrer noopener">go-lanty-client <MoveUpRight size={13}/></a>
        </div>
      </details>
    </div>
  </header>
}

function App() {
  return <div className="site-shell">
    <SiteHeader/>
    <main>
      <section className="hero wrap"><div className="hero-copy"><div className="eyebrow"><span className="eyebrow-line"/> YOUR LAN PARTY STARTS HERE</div><h1>Good games.<br/><span>Great company.</span></h1><p className="intro">All your LAN party essentials, in one place. Grab the Lanty client and get everyone in the game.</p><div className="actions"><div className="action-buttons"><Button asChild size="lg"><a href="/api/v1/client/download">Download Lanty client</a></Button><Button asChild variant="outline" size="lg"><a href="/#library">Browse games</a></Button></div><span className="download-note">Download, unzip, and play.</span></div></div>
      <div className="hero-art" aria-hidden="true"><div className="art-grid"/><div className="orbit orbit-one"/><div className="orbit orbit-two"/><div className="art-cross cross-one">+</div><div className="art-cross cross-two">+</div><div className="art-label">LOCAL CONNECTION <span>●</span></div><div className="device"><div className="device-top"><span> LANTY / CLIENT</span><span>● ● ●</span></div><div className="device-screen"><div className="screen-icon"><Gamepad2 size={56} strokeWidth={1.2}/></div><div className="screen-title">READY PLAYER?</div><div className="screen-sub">YOUR NEXT SESSION AWAITS</div><div className="screen-bars"><i/><i/><i/><i/><i/><i/><i/><i/><i/></div></div><div className="device-bottom"><span>PLAYER 01</span><span>● &nbsp;READY TO PLAY</span></div></div><div className="art-tag"><span>01 / 03</span><strong>LET'S<br/>PLAY.</strong><ArrowDownRight size={24}/></div></div></section>
      <section className="steps"><div className="wrap"><div className="section-head"><div><div className="eyebrow"><span className="eyebrow-line"/> GET CONNECTED</div><h2>Three steps to game night.</h2></div><p>Less setup, more play.<br/>That's what we're here for.</p></div><div className="step-grid"><article><div className="step-top"><span>01</span><MonitorDown/></div><h3>Get the client</h3><p>Download Lanty from this server and extract the archive.</p></article><article><div className="step-top"><span>02</span><Cable/></div><h3>Join the network</h3><p>Open the client and connect to your LAN party.</p></article><article><div className="step-top"><span>03</span><Box/></div><h3>Find your game</h3><p>Discover the games available and get playing together.</p></article></div></div></section>
    </main><footer className="footer wrap"><a className="brand footer-brand" href="/">lanty<span className="brand-dot">.</span></a><span>MADE FOR THE MOMENTS BETWEEN GAMES.</span><a href="/docs/index.html">SERVER API DOCS <MoveUpRight size={14}/></a></footer>
  </div>
}

function LibraryPage() {
  return <div className="site-shell">
    <SiteHeader/>
    <PublicLibrary/>
    <footer className="footer wrap"><a className="brand footer-brand" href="/">lanty<span className="brand-dot">.</span></a><span>MADE FOR THE MOMENTS BETWEEN GAMES.</span><a href="/docs/index.html">SERVER API DOCS <MoveUpRight size={14}/></a></footer>
  </div>
}

function Root() {
  const [hash, setHash] = React.useState(window.location.hash)
  const [uploadActive, setUploadActive] = React.useState(false)
  React.useEffect(() => { const update = () => setHash(window.location.hash); window.addEventListener("hashchange", update); return () => window.removeEventListener("hashchange", update) }, [])
  if (hash === "#console" || uploadActive) return <Manage onUploadActivityChange={setUploadActive} />
  if (hash === "#library") return <LibraryPage />
  return <App />
}

createRoot(document.getElementById("root")!).render(<React.StrictMode><Root /></React.StrictMode>)
