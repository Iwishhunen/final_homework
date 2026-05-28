import { Routes, Route, Navigate } from 'react-router-dom'
import Navbar from './components/Navbar'
import ProtectedRoute from './components/ProtectedRoute'
import JobHallPage from './pages/JobHallPage'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import ProfilePage from './pages/ProfilePage'
import ApplyPage from './pages/ApplyPage'
import MyApplicationsPage from './pages/MyApplicationsPage'

export default function App() {
  return (
    <>
      <Navbar />
      <main className="container">
        <Routes>
          <Route path="/jobs" element={<JobHallPage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/profile" element={<ProtectedRoute role="candidate"><ProfilePage /></ProtectedRoute>} />
          <Route path="/apply/:jobId" element={<ProtectedRoute role="candidate"><ApplyPage /></ProtectedRoute>} />
          <Route path="/my-applications" element={<ProtectedRoute role="candidate"><MyApplicationsPage /></ProtectedRoute>} />
          <Route path="*" element={<Navigate to="/jobs" replace />} />
        </Routes>
      </main>
    </>
  )
}
