import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'

import * as authApi from '../../api/auth'
import { refreshSession, type AuthUser } from '../../api/client'
import { AuthContext } from './AuthContext'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null)
  const [loading, setLoading] = useState(true)
  const queryClient = useQueryClient()

  // Pulihkan sesi dari cookie refresh token saat aplikasi dibuka.
  useEffect(() => {
    let active = true
    refreshSession().then((res) => {
      if (!active) return
      setUser(res?.user ?? null)
      setLoading(false)
    })
    return () => {
      active = false
    }
  }, [])

  const value = {
    user,
    loading,
    async login(email: string, password: string) {
      setUser(await authApi.login(email, password))
    },
    async register(email: string, password: string, displayName: string) {
      setUser(await authApi.register(email, password, displayName))
    },
    setJlptLevel(level: number) {
      setUser((u) => (u ? { ...u, jlpt_level: level } : u))
    },
    async logout() {
      await authApi.logout()
      setUser(null)
      queryClient.clear() // buang data milik user sebelumnya
    },
  }

  return <AuthContext value={value}>{children}</AuthContext>
}
