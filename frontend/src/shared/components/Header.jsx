import { useEffect, useRef } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import Brand from './Brand'
import AccountMenu from './AccountMenu'
import Icon from './Icon'

export default function Header({
  compact,
  onToggle,
  profile,
  failed,
  input,
  setInput,
  setQuery,
  clear,
}) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const search = useRef(null)
  useEffect(() => {
    function focus(e) {
      if (e.key === '/' && e.target !== search.current) {
        e.preventDefault()
        search.current.focus()
      }
    }

    document.addEventListener('keydown', focus)
    return () => document.removeEventListener('keydown', focus)
  }, [])
  return (
    <header>
      <div className="wrap bar">
        <button
          id="toggle"
          aria-controls="rail"
          aria-expanded={!compact}
          aria-label="Toggle navigation"
          onClick={onToggle}
        >
          <Icon name="menu" />
        </button>
        <Brand />
        <form
          id="search"
          role="search"
          onSubmit={(e) => {
            e.preventDefault()
            setQuery(input.trim())
            if (pathname !== '/') navigate('/')
          }}
        >
          <button aria-label="Search">
            <Icon name="search" />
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
        <button disabled className="primary" id="upload" aria-label="Upload">
          <Icon name="upload" />
          Upload
        </button>
        <button disabled id="alerts" aria-label="Notifications">
          <Icon name="notifications" />
        </button>
        <AccountMenu profile={profile} failed={failed} />
      </div>
    </header>
  )
}
