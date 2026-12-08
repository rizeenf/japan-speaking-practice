import { apiFetch, setAccessToken, type AuthResponse, type AuthUser } from './client'

export type UserStats = {
  xp: number
  level: number
  coins: number
  current_streak: number
  longest_streak: number
}

export type Me = { user: AuthUser; stats: UserStats }

function postJSON(path: string, body: unknown) {
  return apiFetch<AuthResponse>(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

export async function login(email: string, password: string): Promise<AuthUser> {
  const res = await postJSON('/api/auth/login', { email, password })
  setAccessToken(res.access_token)
  return res.user
}

export async function register(email: string, password: string, displayName: string): Promise<AuthUser> {
  const res = await postJSON('/api/auth/register', { email, password, display_name: displayName })
  setAccessToken(res.access_token)
  return res.user
}

export async function logout(): Promise<void> {
  try {
    await apiFetch<void>('/api/auth/logout', { method: 'POST' })
  } finally {
    setAccessToken(null)
  }
}

export function getMe(): Promise<Me> {
  return apiFetch<Me>('/api/me')
}
