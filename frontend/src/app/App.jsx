import HomePage from '../pages/HomePage/HomePage'
import { BrowserRouter, Navigate, Route, Routes, Link } from 'react-router-dom'
import LoginPage from '../pages/LoginPage/LoginPage'
import AuthLayout from './layouts/AuthLayout'
import './styles.css'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/profile" element={<HomePage showProfile />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<LoginPage register />} />
        <Route path="/forgot-password" element={<Navigate to="/login" replace />} />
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
