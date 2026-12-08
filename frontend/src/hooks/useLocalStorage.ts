import { useEffect, useState } from 'react'

/** useState yang nilainya disimpan di localStorage (bertahan setelah refresh). */
export function useLocalStorage<T>(key: string, initial: T) {
  const [value, setValue] = useState<T>(() => {
    try {
      const stored = localStorage.getItem(key)
      return stored !== null ? (JSON.parse(stored) as T) : initial
    } catch {
      return initial
    }
  })

  useEffect(() => {
    try {
      localStorage.setItem(key, JSON.stringify(value))
    } catch {
      // localStorage bisa tidak tersedia (mode privat); abaikan.
    }
  }, [key, value])

  return [value, setValue] as const
}
