import { useState, useEffect } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { useSession } from '../../shared/hooks/useSession'
import Header from '../../shared/components/Header'
import Sidebar from '../../shared/components/Sidebar'
import './MainLayout.css'

const breakpoint = '(max-width:1150px)'
export default function MainLayout() {
  const session = useSession()
  const { pathname } = useLocation()
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [pathname])
  const [compact, setCompact] = useState(() => window.matchMedia?.(breakpoint).matches ?? false)
  const [light, setLight] = useState(false)
  const [input, setInput] = useState('')
  const [query, setQuery] = useState('')
  function clear() {
    setInput('')
    setQuery('')
  }
  useEffect(() => {
    const media = window.matchMedia?.(breakpoint)
    function resize(e) {
      setCompact(e.matches)
    }

    media?.addEventListener('change', resize)
    return () => media?.removeEventListener('change', resize)
  }, [])
  return (
    <div className={`main-layout${compact ? ' compact' : ''}${light ? ' light' : ''}`}>
      <Header
        compact={compact}
        onToggle={() => setCompact(!compact)}
        profile={session.profile}
        failed={session.failed}
        input={input}
        setInput={setInput}
        setQuery={setQuery}
        clear={clear}
      />
      <Sidebar light={light} onToggleTheme={() => setLight(!light)} clear={clear} />
      <Outlet context={{ session, query, clear }} />
    </div>
  )
}
