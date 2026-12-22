import { useSession } from '../../shared/hooks/useSession'
import { useSearchParams } from 'react-router-dom'
import AuthLayout from '../../app/layouts/AuthLayout'

export default function LoginPage({ register = false }) {
  const { profile, failed, logout } = useSession()
  const [params] = useSearchParams()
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
