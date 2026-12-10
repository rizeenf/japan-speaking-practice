import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useState } from 'react'

import { createAttempt, scoreAttempt, type AttemptResult, type ScoreResult, type ScoreTarget } from '../../api/practice'
import { useAuth } from '../auth/AuthContext'

/** Query yang basi setelah attempt baru tersimpan. */
const STALE_AFTER_ATTEMPT = ['attempts', 'best', 'stats', 'progress', 'drill']

/**
 * Kirim rekaman untuk dinilai. User login → disimpan (createAttempt) lalu
 * cache riwayat/progres ditandai basi; tamu → hanya dinilai (scoreAttempt).
 */
export function useScoring() {
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const [result, setResult] = useState<ScoreResult | AttemptResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  const submit = useCallback(
    async (audio: Blob, target: ScoreTarget) => {
      setResult(null)
      setError(null)
      setLoading(true)
      try {
        if (user) {
          setResult(await createAttempt(audio, target))
          for (const key of STALE_AFTER_ATTEMPT) void queryClient.invalidateQueries({ queryKey: [key] })
        } else {
          setResult(await scoreAttempt(audio, target))
        }
      } catch (e) {
        setError(e instanceof Error ? e.message : 'Terjadi kesalahan.')
      } finally {
        setLoading(false)
      }
    },
    [user, queryClient],
  )

  const reset = useCallback(() => {
    setResult(null)
    setError(null)
  }, [])

  return { result, error, loading, submit, reset }
}
