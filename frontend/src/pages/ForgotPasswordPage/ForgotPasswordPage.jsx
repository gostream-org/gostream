import { Link } from 'react-router-dom'
import AuthLayout from '../../app/layouts/AuthLayout'
import AccountForm from '../../features/auth/components/AccountForm'

export default function ForgotPasswordPage() {
  return (
    <AuthLayout
      title="Forgot your password?"
      description="Enter your email to request a password reset link."
    >
      <AccountForm mode="recovery" />
      <p className="auth-switch">
        <Link to="/login">Back to sign in</Link>
      </p>
    </AuthLayout>
  )
}
