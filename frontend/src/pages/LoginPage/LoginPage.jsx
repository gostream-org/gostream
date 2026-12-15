import { Link } from 'react-router-dom'
import AuthLayout from '../../app/layouts/AuthLayout'
import LoginForm from '../../features/auth/components/LoginForm'

export default function LoginPage() {
  return (
    <AuthLayout title="Sign in" hideTitle description="Sign in to your GoStream account.">
      <LoginForm />
      <div className="auth-switch">
        <p>New to GoStream?</p>
        <Link className="auth-switch-button" to="/register">
          Create an account
        </Link>
      </div>
    </AuthLayout>
  )
}
