import AccountSettings from './AccountSettings'
import { Navigate, useOutletContext } from 'react-router-dom'
import { useEffect, useState } from 'react'
import { currentUser } from '../../api/authApi'
import Icon from '../../shared/components/Icon'
import './ProfilePage.css'

export default function ProfilePage() {
  const { session } = useOutletContext()
  useEffect(() => {
    document.title = 'My profile · GoStream'
  }, [])
  if (session.profile === null) return <Navigate to="/" replace />
  if (!session.profile)
    return (
      <main className="wrap">
        {session.failed ? (
          <p role="alert">Account service unavailable</p>
        ) : (
          <p role="status">Loading profile…</p>
        )}
      </main>
    )
  return <Profile key={session.profile.id} {...session} />
}

function Profile({ profile, logout, setProfile, failed }) {
  const [uploads, setUploads] = useState()
  useEffect(() => {
    const controller = new AbortController()
    currentUser({ includeUploads: true, signal: controller.signal }).then(
      (user) => {
        if (controller.signal.aborted) return
        if (!user || user.id !== profile.id) {
          setProfile(user)
          return
        }
        setUploads(user.uploads ?? null)
      },
      () => {
        if (!controller.signal.aborted) setUploads(null)
      },
    )
    return () => controller.abort()
  }, [profile.id, setProfile])

  return (
    <main className="wrap account-profile" aria-label="My profile">
      <div className="profile-header">
        <span aria-hidden="true">{profile.displayName?.[0]}</span>
        <div>
          <h1>{profile.displayName}</h1>
          <p>{profile.email || 'Email unavailable'}</p>
        </div>
        <button onClick={logout}>Sign out</button>
      </div>
      {failed && <p role="alert">Sign out failed. Please try again.</p>}
      <AccountSettings profile={profile} setProfile={setProfile} />
      <h2>My videos {uploads && <span>{uploads.length}</span>}</h2>
      {uploads === undefined && <p role="status">Loading videos…</p>}
      {uploads === null && <p role="alert">Couldn’t load your videos.</p>}
      {uploads?.length === 0 && (
        <div className="empty">
          <Icon name="video" />
          <p>You haven’t uploaded any videos yet.</p>
        </div>
      )}
      {uploads?.length > 0 && (
        <ul>
          {uploads.map((video) => (
            <li key={video.id}>
              <div className="video-cover">
                <Icon name="video" />
              </div>
              <h3>{video.title}</h3>
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}
