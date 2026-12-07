import { apiFetch } from './client'

export type Segment = {
  text: string
  start: number
  end: number
}

export type Transcript = {
  text: string
  duration: number
  segments: Segment[]
}

export function transcribe(audio: Blob): Promise<Transcript> {
  const form = new FormData()
  form.append('audio', audio, `recording.${extensionFor(audio.type)}`)
  return apiFetch<Transcript>('/api/speech/transcribe', { method: 'POST', body: form })
}

// Chrome/Firefox merekam webm, Safari merekam mp4. ffmpeg di backend bisa
// membaca keduanya; ekstensi hanya membantu ffmpeg menebak format.
export function extensionFor(mime: string): string {
  if (mime.includes('mp4')) return 'mp4'
  if (mime.includes('ogg')) return 'ogg'
  return 'webm'
}
