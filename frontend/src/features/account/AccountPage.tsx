import { Link } from 'react-router'

import { useAuth } from '../auth/AuthContext'

/** Tab "Saya" (mobile): menu yang tidak muat di tab bar. */
export function AccountPage() {
  const { user, logout } = useAuth()

  return (
    <main className="page">
      <h1>Saya</h1>
      {user ? (
        <section className="card account-head">
          <strong>{user.display_name}</strong>
          <span className="muted">{user.email}</span>
          {user.jlpt_level !== null && <span className="chip">Level awal N{user.jlpt_level}</span>}
        </section>
      ) : (
        <section className="card">
          <p>Masuk untuk menyimpan skor, mengumpulkan XP, dan mengerjakan drill harian.</p>
          <div className="button-row">
            <Link to="/login" className="primary-btn">Masuk</Link>
            <Link to="/register" className="secondary-btn">Daftar</Link>
          </div>
        </section>
      )}

      <ul className="menu-list">
        {user && (
          <>
            <li><Link to="/progress">📈 Progres <span className="muted">XP, streak, badge</span></Link></li>
            <li><Link to="/history">📜 Riwayat <span className="muted">skor latihan</span></Link></li>
            <li><Link to="/placement">✨ Tes level <span className="muted">ulangi placement</span></Link></li>
          </>
        )}
        <li><Link to="/about">ℹ️ Tentang <span className="muted">kredit</span></Link></li>
      </ul>

      {user && (
        <button type="button" className="secondary-btn" onClick={() => void logout()}>
          Keluar
        </button>
      )}
    </main>
  )
}
