import { Link } from 'react-router-dom'
import AuthLayout from '../../app/layouts/AuthLayout'
import AccountForm from '../../features/auth/components/AccountForm'

export default function RegisterPage() {
  return (
    <AuthLayout
      title="Create your account"
      description="Join GoStream and find your next favorite video."
    >
      <AccountForm mode="register" />
      <div className="auth-switch">
        <p>Already have an account?</p>
        <Link className="auth-switch-button" to="/login">
          Sign in
        </Link>
      </div>
    </AuthLayout>
  )
}
