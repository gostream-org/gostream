import { BrowserRouter, Navigate, Route, Routes, Link } from 'react-router-dom'
import LoginPage from '../pages/LoginPage/LoginPage'
import UploadPage from '../pages/UploadPage/UploadPage'
import AuthLayout from './layouts/AuthLayout'
import './styles.css'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<LoginPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<LoginPage register />} />
        <Route path="/upload" element={<UploadPage />} />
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
