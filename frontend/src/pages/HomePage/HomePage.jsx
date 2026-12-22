import { useEffect, useState, useRef } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import Brand from '../../shared/components/Brand'
import { useSession } from '../../api/useSession'
import ProfilePage from '../ProfilePage/ProfilePage'
import Icon from './Icon'
import './HomePage.css'

function Account({ profile, failed }) {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const container = useRef(null)
  useEffect(() => {
    if (!open) return
    function dismiss(e) {
      if (e.key === 'Escape' || (e.type === 'pointerdown' && !container.current.contains(e.target)))
        setOpen(false)
    }
    document.addEventListener('keydown', dismiss)
    document.addEventListener('pointerdown', dismiss)
    return () => {
      document.removeEventListener('keydown', dismiss)
      document.removeEventListener('pointerdown', dismiss)
    }
  }, [open])
  return (
    <div ref={container}>
      <button
        disabled={profile === undefined && !failed}
        id="account"
        aria-label="Account"
        aria-expanded={profile ? undefined : open}
        onClick={() => (profile ? navigate('/profile') : setOpen(!open))}
      >
        {profile?.displayName?.[0] || <Icon name="user" />}
      </button>
      {open && (
        <div id="popup">
          <a href="/api/auth/login">Sign in</a>
          <a href="/api/auth/register">Create an account</a>
          {failed && <strong role="alert">Account service unavailable</strong>}
        </div>
      )}
    </div>
  )
}

function NavigationItem({ name, label = name }) {
  return (
    <button disabled title={label} aria-label={label}>
      <Icon name={name} />
      <span className="label-text">{label}</span>
    </button>
  )
}

function Feed({ query, clear }) {
  return (
    <main className="wrap">
      {!query && (
        <section className="shorts-shelf">
          <div className="section-title">
            <h2>
              <Icon name="Shorts" />
              Shorts
            </h2>
            <div className="row">
              <a aria-disabled="true">Watch all</a>
              <button disabled aria-label="Previous Shorts">
                <Icon name="arrow" />
              </button>
              <button disabled aria-label="More Shorts">
                <Icon name="arrow" />
              </button>
            </div>
          </div>
          <p>No Shorts available yet</p>
        </section>
      )}
      <div className="section-title">
        <h1>{query ? `Search results for “${query}”` : 'Explore'}</h1>
        <label className="sorting">
          <Icon name="sort" />
          <select aria-label="Sort videos" disabled>
            <option>Latest</option>
            <option>Popular</option>
          </select>
        </label>
      </div>
      <section className="empty">
        <h2>No videos found</h2>
        {query && (
          <button className="primary" onClick={clear}>
            Clear search
          </button>
        )}
      </section>
    </main>
  )
}

const breakpoint = '(max-width:1150px)'
export default function HomePage({ showProfile = false }) {
  const session = useSession()
  const navigate = useNavigate()
  useEffect(() => {
    document.title = showProfile ? 'My profile · GoStream' : 'GoStream'
    window.scrollTo(0, 0)
  }, [showProfile])
  const [compact, setCompact] = useState(() => window.matchMedia?.(breakpoint).matches ?? false)
  const [light, setLight] = useState(false)
  const [input, setInput] = useState('')
  const [query, setQuery] = useState('')
  const search = useRef(null)
  function clear() {
    setInput('')
    setQuery('')
  }
  useEffect(() => {
    const media = window.matchMedia?.(breakpoint)
    function resize(e) {
      setCompact(e.matches)
    }
    function focus(e) {
      if (e.key === '/' && e.target !== search.current) {
        e.preventDefault()
        search.current.focus()
      }
    }
    media?.addEventListener('change', resize)
    document.addEventListener('keydown', focus)
    return () => {
      media?.removeEventListener('change', resize)
      document.removeEventListener('keydown', focus)
    }
  }, [])
  return (
    <div className={`home-page${compact ? ' compact' : ''}${light ? ' light' : ''}`}>
      <header>
        <div className="wrap bar">
          <button
            id="toggle"
            aria-controls="rail"
            aria-expanded={!compact}
            aria-label="Toggle navigation"
            onClick={() => setCompact(!compact)}
          >
            <svg viewBox="0 0 24 24">
              <path d="M3 5h18M3 12h18M3 19h18" />
            </svg>
          </button>
          <Brand />
          <form
            id="search"
            role="search"
            onSubmit={(e) => {
              e.preventDefault()
              setQuery(input.trim())
              if (showProfile) navigate('/')
            }}
          >
            <button aria-label="Search">
              <svg viewBox="0 0 24 24">
                <circle cx="10.5" cy="10.5" r="7.5" />
                <path d="m16 16 5 5" />
              </svg>
            </button>
            <input
              ref={search}
              id="query"
              aria-label="Search videos or channels"
              placeholder="Search videos or channels"
              autoComplete="off"
              value={input}
              onChange={(e) => setInput(e.target.value)}
            />
            <button
              type="button"
              aria-label="Clear search"
              id="clear"
              hidden={!input}
              onClick={clear}
            >
              ×
            </button>
            <kbd>/</kbd>
          </form>
          <button disabled className="btn primary" id="upload" aria-label="Upload">
            <svg viewBox="0 0 24 24">
              <path d="M12 16V3m-6 6 6-6 6 6M3 15v4q0 2 2 2h14q2 0 2-2v-4" />
            </svg>
            Upload
          </button>
          <button disabled id="alerts" aria-label="Notifications">
            <svg viewBox="0 0 24 24">
              <path d="M5 10a7 7 0 0 1 14 0c0 3 1 5 2 7H3c1-2 2-4 2-7M10 21h4" />
            </svg>
          </button>
          <Account profile={session.profile} failed={session.failed} />
        </div>
      </header>
      <aside id="rail" aria-label="Main navigation">
        <Link
          to="/"
          aria-current={showProfile ? undefined : 'page'}
          aria-label="Home"
          title="Home"
          onClick={clear}
        >
          <Icon name="home" />
          <span className="label-text">Home</span>
        </Link>
        <NavigationItem name="Shorts" />
        <NavigationItem name="trending" label="Trending" />
        <NavigationItem name="subscriptions" label="Subscriptions" />
        <h3>Library</h3>
        <NavigationItem name="history" label="History" />
        <NavigationItem name="later" label="Watch later" />
        <NavigationItem name="liked" label="Liked videos" />
        <NavigationItem name="playlists" label="Playlists" />
        <h3>Subscriptions</h3>
        <small>Follow a channel to see it here.</small>
        <div className="rail-foot">
          <button
            id="theme"
            aria-label="Switch theme"
            title="Switch theme"
            onClick={() => setLight(!light)}
          >
            <Icon name="sun" />
            <span className="label-text">{light ? 'Dark' : 'Light'} mode</span>
          </button>
        </div>
      </aside>
      {showProfile ? (
        session.profile ? (
          <ProfilePage key={session.profile.id} {...session} />
        ) : session.profile === null ? (
          <Navigate to="/" replace />
        ) : (
          <main className="wrap">
            {session.failed ? (
              <p role="alert">Account service unavailable</p>
            ) : (
              <p role="status">Loading profile…</p>
            )}
          </main>
        )
      ) : (
        <Feed query={query} clear={clear} />
      )}
    </div>
  )
}
