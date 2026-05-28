import { Routes, Route, Navigate } from 'react-router-dom'
import Layout from './components/Layout'
import ProtectedRoute from './components/ProtectedRoute'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import JobManagePage from './pages/JobManagePage'
import ApplicationPage from './pages/ApplicationPage'
import AIChatPage from './pages/AIChatPage'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route path="/*" element={
        <ProtectedRoute role="hr">
          <Layout>
            <Routes>
              <Route path="/jobs" element={<JobManagePage />} />
              <Route path="/applications" element={<ApplicationPage />} />
              <Route path="/ai-chat" element={<AIChatPage />} />
              <Route path="*" element={<Navigate to="/jobs" replace />} />
            </Routes>
          </Layout>
        </ProtectedRoute>
      } />
    </Routes>
  )
}
