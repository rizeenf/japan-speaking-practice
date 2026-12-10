import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { BrowserRouter, Navigate, NavLink, Route, Routes, useLocation } from 'react-router'
import type { ReactNode } from 'react'

import { getProgress } from './api/progress'
import { useAuth } from './features/auth/AuthContext'
import { AuthPage } from './features/auth/AuthPage'
import { AuthProvider } from './features/auth/AuthProvider'
import { RequireAuth } from './features/auth/RequireAuth'
import { AboutPage } from './features/about/AboutPage'
import { DrillPage } from './features/drill/DrillPage'
import { PlacementPage } from './features/placement/PlacementPage'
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

/** User login yang belum ikut placement test diarahkan ke /placement dulu. */
function PlacementGate({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const { pathname } = useLocation()
  if (user && user.jlpt_level === null && !['/placement', '/about'].includes(pathname)) return <Navigate to="/placement" replace />
  return children
}

function NavBar() {
  const { user, loading, logout } = useAuth()
  // Sebelum placement selesai, menu lain disembunyikan.
  const needsPlacement = user?.jlpt_level === null
  return (
    <nav className="nav">
      {needsPlacement ? (
        <NavLink to="/placement">Tes level ✨</NavLink>
      ) : (
        <>
          <NavLink to="/" end>Latihan</NavLink>
          <NavLink to="/shadowing">Shadowing</NavLink>
          {user && <NavLink to="/drill">Drill</NavLink>}
          {user && <NavLink to="/history">Riwayat</NavLink>}
          {user && <NavLink to="/progress">Progres</NavLink>}
          {user && <NavLink to="/placement">Level N{user.jlpt_level}</NavLink>}
        </>
      )}
      <NavLink to="/about">Tentang</NavLink>
      <span className="nav-spacer" />
      {!loading &&
        (user ? (
          <>
            {!needsPlacement && <ProgressChip />}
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
          <PlacementGate>
          <Routes>
            <Route path="/" element={<TranscribePage />} />
            <Route path="/shadowing" element={<ShadowingPage />} />
            <Route path="/about" element={<AboutPage />} />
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
              path="/placement"
              element={
                <RequireAuth>
                  <PlacementPage />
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
          </PlacementGate>
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
