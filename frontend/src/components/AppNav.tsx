import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link, NavLink, useLocation } from 'react-router'

import { getProgress } from '../api/progress'
import { useAuth } from '../features/auth/AuthContext'

/** Ringkas: level, streak, coin. Hanya dirender saat login. */
function ProgressChip({ showLevel = true }: { showLevel?: boolean }) {
  const { data } = useQuery({ queryKey: ['progress'], queryFn: getProgress })
  if (!data) return null
  return (
    <span className="nav-progress muted" aria-label={`Level ${data.level.level}, streak ${data.streak} hari, ${data.coins} coin`}>
      {showLevel && `Lv ${data.level.level} · `}🔥 {data.streak} · 🪙 {data.coins}
    </span>
  )
}

// --- Desktop (≥ 768 px): navbar atas berisi semua menu ---

export function DesktopNav() {
  const { user, loading, logout } = useAuth()
  // Sebelum placement selesai, menu lain disembunyikan.
  const needsPlacement = user?.jlpt_level === null
  return (
    <nav className="nav desktop-only" aria-label="Menu utama">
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

// --- Mobile (< 768 px): bar atas (judul) + tab bar bawah ---

const TITLES: Record<string, string> = {
  '/': 'Latihan',
  '/shadowing': 'Shadowing',
  '/drill': 'Drill harian',
  '/me': 'Saya',
  '/history': 'Riwayat',
  '/progress': 'Progres',
  '/placement': 'Tes level',
  '/about': 'Tentang',
  '/login': 'Masuk',
  '/register': 'Daftar',
}
/** Halaman yang dibuka dari tab "Saya": bar atas diberi tombol kembali. */
const UNDER_ME = ['/history', '/progress', '/placement', '/about']

export function MobileTopBar() {
  const { user, logout } = useAuth()
  const { pathname } = useLocation()
  const needsPlacement = user?.jlpt_level === null
  const back = !needsPlacement && UNDER_ME.includes(pathname)
  return (
    <header className="topbar mobile-only">
      {back && (
        <Link to="/me" className="topbar-back" aria-label="Kembali ke Saya">
          ‹
        </Link>
      )}
      <span className="topbar-title">{TITLES[pathname] ?? ''}</span>
      <span className="nav-spacer" />
      {user && !needsPlacement && <ProgressChip showLevel={false} />}
      {needsPlacement && (
        <button type="button" className="link-btn" onClick={() => void logout()}>Keluar</button>
      )}
    </header>
  )
}

function Tab({ to, label, icon, end }: { to: string; label: string; icon: ReactNode; end?: boolean }) {
  return (
    <NavLink to={to} end={end} className="tab">
      <span className="tab-icon" aria-hidden>{icon}</span>
      <span>{label}</span>
    </NavLink>
  )
}

// Ikon garis sederhana (inline SVG, tanpa library).
const svg = (d: ReactNode) => (
  <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    {d}
  </svg>
)
const ICONS = {
  mic: svg(<><rect x="9" y="3" width="6" height="11" rx="3" /><path d="M5 11a7 7 0 0 0 14 0M12 18v3" /></>),
  repeat: svg(<><path d="M17 2l3 3-3 3" /><path d="M4 11V9a4 4 0 0 1 4-4h12" /><path d="M7 22l-3-3 3-3" /><path d="M20 13v2a4 4 0 0 1-4 4H4" /></>),
  target: svg(<><circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="5" /><circle cx="12" cy="12" r="1" /></>),
  user: svg(<><circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" /></>),
}

export function MobileTabBar() {
  const { user } = useAuth()
  const { pathname } = useLocation()
  // Selama placement belum selesai, tab disembunyikan (lihat PlacementGate).
  if (user?.jlpt_level === null) return null
  const meActive = pathname === '/me' || UNDER_ME.includes(pathname) || pathname === '/login' || pathname === '/register'
  return (
    <nav className="tabbar mobile-only" aria-label="Menu utama">
      <Tab to="/" end label="Latihan" icon={ICONS.mic} />
      <Tab to="/shadowing" label="Shadowing" icon={ICONS.repeat} />
      <Tab to="/drill" label="Drill" icon={ICONS.target} />
      <NavLink to="/me" className={`tab${meActive ? ' active' : ''}`}>
        <span className="tab-icon" aria-hidden>{ICONS.user}</span>
        <span>Saya</span>
      </NavLink>
    </nav>
  )
}
