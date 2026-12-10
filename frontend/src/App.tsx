import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router'
import type { ReactNode } from 'react'

import { DesktopNav, MobileTabBar, MobileTopBar } from './components/AppNav'
import { AccountPage } from './features/account/AccountPage'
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

/** User login yang belum ikut placement test diarahkan ke /placement dulu. */
function PlacementGate({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const { pathname } = useLocation()
  if (user && user.jlpt_level === null && !['/placement', '/about'].includes(pathname)) return <Navigate to="/placement" replace />
  return children
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AuthProvider>
          <DesktopNav />
          <MobileTopBar />
          <PlacementGate>
          <Routes>
            <Route path="/" element={<TranscribePage />} />
            <Route path="/shadowing" element={<ShadowingPage />} />
            <Route path="/about" element={<AboutPage />} />
            <Route path="/me" element={<AccountPage />} />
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
          <MobileTabBar />
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
