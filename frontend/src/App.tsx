import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { BrowserRouter, NavLink, Route, Routes } from 'react-router'

import { getProgress } from './api/progress'
import { useAuth } from './features/auth/AuthContext'
import { AuthPage } from './features/auth/AuthPage'
import { AuthProvider } from './features/auth/AuthProvider'
import { RequireAuth } from './features/auth/RequireAuth'
import { DrillPage } from './features/drill/DrillPage'
import { HistoryPage } from './features/history/HistoryPage'
import { ProgressPage } from './features/progress/ProgressPage'
import { TranscribePage } from './features/practice/TranscribePage'
import { ShadowingPage } from './features/shadowing/ShadowingPage'

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

/** Ringkas di navbar: level, streak, coin. Hanya dirender saat login. */
function ProgressChip() {
  const { data } = useQuery({ queryKey: ['progress'], queryFn: getProgress })
  if (!data) return null
  return (
    <span className="nav-progress muted" aria-label={`Level ${data.level.level}, streak ${data.streak} hari, ${data.coins} coin`}>
      Lv {data.level.level} · 🔥 {data.streak} · 🪙 {data.coins}
    </span>
  )
}

function NavBar() {
  const { user, loading, logout } = useAuth()
  return (
    <nav className="nav">
      <NavLink to="/" end>Latihan</NavLink>
      <NavLink to="/shadowing">Shadowing</NavLink>
      {user && <NavLink to="/drill">Drill</NavLink>}
      {user && <NavLink to="/history">Riwayat</NavLink>}
      {user && <NavLink to="/progress">Progres</NavLink>}
      <span className="nav-spacer" />
      {!loading &&
        (user ? (
          <>
            <ProgressChip />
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
            <Route path="/shadowing" element={<ShadowingPage />} />
            <Route path="/login" element={<AuthPage mode="login" />} />
            <Route path="/register" element={<AuthPage mode="register" />} />
            <Route
              path="/progress"
              element={
                <RequireAuth>
                  <ProgressPage />
                </RequireAuth>
              }
            />
            <Route
              path="/drill"
              element={
                <RequireAuth>
                  <DrillPage />
                </RequireAuth>
              }
            />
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
