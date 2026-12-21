import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router-dom'
import Brand from '../../shared/components/Brand'
import './AuthLayout.css'

export default function AuthLayout({ title, description, children, hideTitle = false }) {
  const headingRef = useRef(null)
  const { pathname } = useLocation()
  useEffect(() => {
    document.title = `${title} · GoStream`
    headingRef.current?.focus({ preventScroll: true })
    window.scrollTo(0, 0)
  }, [title, pathname])
  return (
    <div className="login-page">
      <header className="site-header">
        <div className="header-inner">
          <Brand />
          <span className="header-label">Your place for great videos</span>
        </div>
      </header>
      <main className="login-main">
        <section className="login-card" aria-labelledby="auth-title">
          <div className="login-symbol" aria-hidden="true">
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <rect x="5" y="10" width="14" height="11" rx="3" />
              <path d="M8 10V7a4 4 0 0 1 8 0v3M12 14v3" />
            </svg>
          </div>
          <h1
            className={hideTitle ? 'sr-only' : undefined}
            id="auth-title"
            ref={headingRef}
            tabIndex={-1}
          >
            {title}
          </h1>
          <p className="login-intro">{description}</p>
          {children}
        </section>
      </main>
      <footer className="site-footer">© {new Date().getFullYear()} GoStream</footer>
    </div>
  )
}
