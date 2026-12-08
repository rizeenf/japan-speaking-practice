import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, NavLink, Route, Routes } from 'react-router'

import { useAuth } from './features/auth/AuthContext'
import { AuthPage } from './features/auth/AuthPage'
import { AuthProvider } from './features/auth/AuthProvider'
import { RequireAuth } from './features/auth/RequireAuth'
import { HistoryPage } from './features/history/HistoryPage'
import { TranscribePage } from './features/practice/TranscribePage'

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

function NavBar() {
  const { user, loading, logout } = useAuth()
  return (
    <nav className="nav">
      <NavLink to="/" end>Latihan</NavLink>
      {user && <NavLink to="/history">Riwayat</NavLink>}
      <span className="nav-spacer" />
      {!loading &&
        (user ? (
          <>
            <span className="muted">{user.display_name}</span>
            <button type="button" className="link-btn" onClick={() => void logout()}>Keluar</button>
          </>
        ) : (
          <NavLink to="/login">Masuk</NavLink>
        ))}
    </nav>
  )
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AuthProvider>
          <NavBar />
          <Routes>
            <Route path="/" element={<TranscribePage />} />
            <Route path="/login" element={<AuthPage mode="login" />} />
            <Route path="/register" element={<AuthPage mode="register" />} />
            <Route
              path="/history"
              element={
                <RequireAuth>
                  <HistoryPage />
                </RequireAuth>
              }
            />
          </Routes>
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
