export const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// Access token hanya di memori (bukan localStorage) supaya tidak bisa dicuri
// lewat XSS yang membaca storage. Saat reload, sesi dipulihkan lewat
// refresh token di cookie httpOnly.
let accessToken: string | null = null

export function setAccessToken(token: string | null) {
  accessToken = token
}

export type AuthUser = {
  id: number
  email: string
  display_name: string
  timezone: string
  /** level JLPT hasil placement test; null = belum ikut */
  jlpt_level: number | null
}

export type AuthResponse = { access_token: string; user: AuthUser }

// Satu refresh yang sedang berjalan dipakai bersama. Refresh token sekali
// pakai (dirotasi server), jadi dua refresh paralel akan membuat yang kedua gagal.
let refreshing: Promise<AuthResponse | null> | null = null

export function refreshSession(): Promise<AuthResponse | null> {
  refreshing ??= (async () => {
    try {
      const res = await fetch(`${API_URL}/api/auth/refresh`, { method: 'POST', credentials: 'include' })
      if (!res.ok) {
        setAccessToken(null)
        return null
      }
      const body = (await res.json()) as AuthResponse
      setAccessToken(body.access_token)
      return body
    } catch {
      return null
    } finally {
      refreshing = null
    }
  })()
  return refreshing
}

async function rawFetch(path: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers)
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
  try {
    return await fetch(`${API_URL}${path}`, { credentials: 'include', ...init, headers })
  } catch {
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Pastikan API sudah jalan.')
  }
}

/**
 * fetch ke backend dengan access token. Kalau 401 padahal punya token
 * (token kedaluwarsa), refresh sekali lalu ulangi request.
 * Melempar ApiError dengan pesan dari field `error` di body.
 */
export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  let res = await rawFetch(path, init)
  if (res.status === 401 && accessToken) {
    if (await refreshSession()) res = await rawFetch(path, init)
  }

  if (res.status === 204) return undefined as T
  const body = await res.json().catch(() => null)
  if (!res.ok) {
    throw new ApiError(res.status, body?.error ?? `Request gagal (${res.status})`)
  }
  return body as T
}
