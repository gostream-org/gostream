import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import AuthLayout from '../../app/layouts/AuthLayout'
import { currentUser, signOut } from '../../api/authApi'

export default function LoginPage({ register = false }) {
  const [profile, setProfile] = useState()
  const [failed, setFailed] = useState(false)
  const [params] = useSearchParams()

  useEffect(() => {
    let active = true
    currentUser().then(
      (user) => {
        if (active) setProfile(user)
      },
      () => {
        if (active) setFailed(true)
      },
    )
    return () => {
      active = false
    }
  }, [])

  async function logout() {
    try {
      await signOut()
      setProfile(null)
      setFailed(false)
    } catch {
      setFailed(true)
    }
  }

  if (profile)
    return (
      <AuthLayout
        title={`Welcome, ${profile.displayName}`}
        description="You’re signed in to GoStream."
      >
        {failed && <p role="alert">Sign out failed. Please try again.</p>}
        <button className="account-action" onClick={logout}>
          Sign out of GoStream
        </button>
      </AuthLayout>
    )
  if (failed)
    return (
      <AuthLayout title="Sign in unavailable" description="We couldn’t reach the account service.">
        <a className="account-action" href="/login">
          Try again
        </a>
      </AuthLayout>
    )
  if (profile === undefined)
    return <AuthLayout title="GoStream" description="Checking your session…" />

  return (
    <AuthLayout
      title={register ? 'Create an account' : 'Sign in'}
      description="Continue to GoStream’s secure account page."
    >
      {params.has('error') && <p role="alert">Sign in failed. Please try again.</p>}
      <a className="account-action" href={register ? '/api/auth/register' : '/api/auth/login'}>
        {register ? 'Create an account' : 'Sign in'}
      </a>
      <div className="auth-switch">
        <p>{register ? 'Already have an account?' : 'New to GoStream?'}</p>
        <a
          className="auth-switch-button"
          href={register ? '/api/auth/login' : '/api/auth/register'}
        >
          {register ? 'Sign in' : 'Create an account'}
        </a>
      </div>
    </AuthLayout>
  )
}
