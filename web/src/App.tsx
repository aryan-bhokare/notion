import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { isLoggedIn } from './store/auth'
import LoginPage     from './pages/LoginPage'
import RegisterPage  from './pages/RegisterPage'
import WorkspacePage from './pages/WorkspacePage'
import EditorPage    from './pages/EditorPage'

// ProtectedRoute redirects to /login if there's no valid token in localStorage.
// Go concept: this is the React equivalent of the Go auth middleware — guards
// a set of routes from unauthenticated access.
function ProtectedRoute({ children }: { children: React.ReactNode }) {
  return isLoggedIn() ? <>{children}</> : <Navigate to="/login" replace />
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login"      element={<LoginPage />} />
        <Route path="/register"   element={<RegisterPage />} />
        <Route path="/workspaces" element={<ProtectedRoute><WorkspacePage /></ProtectedRoute>} />
        <Route path="/pages/:pageId" element={<ProtectedRoute><EditorPage /></ProtectedRoute>} />
        {/* Default: send logged-in users to workspaces, others to login */}
        <Route path="*" element={<Navigate to={isLoggedIn() ? '/workspaces' : '/login'} replace />} />
      </Routes>
    </BrowserRouter>
  )
}
