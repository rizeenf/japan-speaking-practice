import { createContext, useContext } from 'react'

import type { AuthUser } from '../../api/client'

export type AuthState = {
  user: AuthUser | null
  /** true selama sesi sedang dipulihkan saat halaman pertama dibuka */
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string, displayName: string) => Promise<void>
  logout: () => Promise<void>
  /** dipanggil setelah placement test selesai */
  setJlptLevel: (level: number) => void
}

export const AuthContext = createContext<AuthState | null>(null)

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth harus dipakai di dalam <AuthProvider>')
  return ctx
}
