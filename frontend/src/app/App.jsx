import { BrowserRouter, Navigate, Route, Routes, Link } from 'react-router-dom'
import LoginPage from '../pages/LoginPage/LoginPage'
import RegisterPage from '../pages/RegisterPage/RegisterPage'
import ForgotPasswordPage from '../pages/ForgotPasswordPage/ForgotPasswordPage'
import AuthLayout from './layouts/AuthLayout'
import './styles.css'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Navigate to="/login" replace />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route
          path="*"
          element={
            <AuthLayout title="Page not found" description="This page does not exist.">
              <Link className="auth-link" to="/login">
                Back to sign in
              </Link>
            </AuthLayout>
          }
        />
      </Routes>
    </BrowserRouter>
  )
}
