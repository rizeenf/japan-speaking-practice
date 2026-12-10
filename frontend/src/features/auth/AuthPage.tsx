import { useState, type FormEvent } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router'

import { useAuth } from './AuthContext'

type Mode = 'login' | 'register'

export function AuthPage({ mode }: { mode: Mode }) {
  const auth = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from ?? '/'

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  if (auth.user) return <Navigate to={from} replace />

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      if (mode === 'login') {
        await auth.login(email, password)
        navigate(from, { replace: true })
      } else {
        await auth.register(email, password, displayName)
        navigate('/placement', { replace: true })
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Terjadi kesalahan.')
    } finally {
      setSubmitting(false)
    }
  }

  const isLogin = mode === 'login'
  return (
    <main className="page narrow">
      <h1>{isLogin ? 'Masuk' : 'Daftar'}</h1>
      <form className="card form" onSubmit={handleSubmit}>
        {!isLogin && (
          <label>
            Nama tampilan
            <input value={displayName} onChange={(e) => setDisplayName(e.target.value)} required maxLength={50} />
          </label>
        )}
        <label>
          Email
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" />
        </label>
        <label>
          Password
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={isLogin ? undefined : 8}
            autoComplete={isLogin ? 'current-password' : 'new-password'}
          />
        </label>
        {error && <p className="error">{error}</p>}
        <button type="submit" disabled={submitting}>
          {submitting ? 'Memproses…' : isLogin ? 'Masuk' : 'Daftar'}
        </button>
      </form>
      <p className="muted">
        {isLogin ? (
          <>Belum punya akun? <Link to="/register" state={location.state}>Daftar</Link></>
        ) : (
          <>Sudah punya akun? <Link to="/login" state={location.state}>Masuk</Link></>
        )}
      </p>
    </main>
  )
}
