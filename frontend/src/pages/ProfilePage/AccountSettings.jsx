import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { updateDisplayName } from '../../api/authApi'

export default function AccountSettings({ profile, setProfile }) {
  const [params] = useSearchParams()
  const [name, setName] = useState(profile.displayName)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)
  const value = name.trim()
  const invalid = !value || [...value].length > 60
  async function save(e) {
    e.preventDefault()
    if (invalid || saving || value === profile.displayName) return
    setSaving(true)
    setError('')
    setSaved(false)
    try {
      const displayName = await updateDisplayName(value)
      setProfile((current) => (current?.id === profile.id ? { ...current, displayName } : current))
      setName(displayName)
      setSaved(true)
    } catch (err) {
      if (err.response?.status === 401) setProfile(null)
      else setError('Couldn’t save your display name. Please try again.')
    } finally {
      setSaving(false)
    }
  }
  return (
    <section className="account-settings" aria-label="Account settings">
      <h2>Account settings</h2>
      {params.get('error') === 'account' && (
        <p role="alert">Couldn’t complete the account change. Please try again.</p>
      )}
      <div className="settings-card">
        <form onSubmit={save}>
          <div>
            <label htmlFor="display-name">Display name</label>
            <p id="name-help">Shown on GoStream only. Use 1–60 characters.</p>
          </div>
          <div className="name-controls">
            <input
              id="display-name"
              aria-describedby="name-help"
              required
              value={name}
              disabled={saving}
              onChange={(e) => {
                setName(e.target.value)
                setSaved(false)
                setError('')
              }}
            />
            <button
              className="primary"
              disabled={saving || invalid || value === profile.displayName}
            >
              {saving ? 'Saving…' : 'Save'}
            </button>
          </div>
          {error && <p role="alert">{error}</p>}
          {saved && <p role="status">Display name saved.</p>}
        </form>
        <form action="/api/auth/email" method="post">
          <div>
            <h3>Email address</h3>
            <p>Your email is also your Keycloak sign-in address.</p>
          </div>
          <button>Change email</button>
        </form>
        <form action="/api/auth/password" method="post">
          <div>
            <h3>Password</h3>
            <p>Change your password securely in Keycloak.</p>
          </div>
          <button>Change password</button>
        </form>
      </div>
    </section>
  )
}
