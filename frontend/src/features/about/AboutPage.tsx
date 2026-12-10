import { VOICEVOX_CREDIT } from '../practice/voicevox'

export function AboutPage() {
  return (
    <main className="page narrow">
      <h1>Tentang aplikasi</h1>
      <section className="card">
        <p>
          Latihan berbicara bahasa Jepang: baca atau tirukan kalimat, lalu ucapanmu dikenali dan dinilai per mora
          (akurasi, kelengkapan, kelancaran). Semua berjalan di server sendiri, tanpa layanan berbayar.
        </p>
        <p className="muted">Pitch accent belum dinilai. Semua kalimat latihan ditulis sendiri.</p>
      </section>

      <section className="card">
        <h2>Kredit</h2>
        <ul>
          <li>
            Contoh suara: <strong>{VOICEVOX_CREDIT}</strong> (
            <a href="https://voicevox.hiroshiba.jp/" target="_blank" rel="noreferrer">VOICEVOX</a>)
          </li>
          <li>Pengenalan ucapan: ReazonSpeech (k2 v2) lewat sherpa-onnx</li>
          <li>Analisis bacaan: kagome + kamus IPA</li>
        </ul>
      </section>
    </main>
  )
}
