import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import Icon from './Icon'

export default function AccountMenu({ profile, failed }) {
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
