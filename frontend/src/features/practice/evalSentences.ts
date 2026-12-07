import { stripFurigana } from '../../components/parseFurigana'

// 10 kalimat N5 untuk uji akurasi Whisper (fase 1). Ditulis sendiri,
// bukan dari buku/soal JLPT. Tiap kalimat menguji bunyi yang sering bermasalah.
//
// `ruby` memakai format 漢字{かな} untuk furigana; `text` diturunkan darinya.
// Teks HARUS sama urutan dan isinya dengan backend/cmd/evalwhisper/main.go.
// Nanti diganti materi dari database (fase 4).
const RAW = [
  { id: '01', ruby: '毎朝{まいあさ}コーヒーを飲{の}みます。', meaning: 'Setiap pagi saya minum kopi.', focus: 'vokal panjang ー' },
  { id: '02', ruby: '切手{きって}を三枚{さんまい}買{か}いました。', meaning: 'Saya membeli tiga lembar perangko.', focus: 'っ kecil, ん' },
  { id: '03', ruby: '学校{がっこう}まで自転車{じてんしゃ}で行{い}きます。', meaning: 'Saya pergi ke sekolah naik sepeda.', focus: 'がっこう, じてんしゃ' },
  { id: '04', ruby: '昨日{きのう}は雨{あめ}でしたから、家{いえ}にいました。', meaning: 'Kemarin hujan, jadi saya di rumah.', focus: 'kalimat panjang dengan jeda' },
  { id: '05', ruby: 'この靴{くつ}はちょっと大{おお}きいです。', meaning: 'Sepatu ini agak besar.', focus: 'ちょっと, おおきい' },
  { id: '06', ruby: '東京駅{とうきょうえき}で友達{ともだち}に会{あ}いました。', meaning: 'Saya bertemu teman di Stasiun Tokyo.', focus: 'とうきょう (vokal panjang)' },
  { id: '07', ruby: '机{つくえ}の上{うえ}に本{ほん}が二冊{にさつ}あります。', meaning: 'Ada dua buku di atas meja.', focus: 'つ, さつ' },
  { id: '08', ruby: 'すみません、トイレはどこですか。', meaning: 'Permisi, toiletnya di mana?', focus: 'す, はどこ' },
  { id: '09', ruby: '来週{らいしゅう}、病院{びょういん}へ行{い}かなければなりません。', meaning: 'Minggu depan saya harus ke rumah sakit.', focus: 'びょういん, kalimat panjang' },
  { id: '10', ruby: '冷{つめ}たい水{みず}を一杯{いっぱい}ください。', meaning: 'Tolong segelas air dingin.', focus: 'つめたい, いっぱい' },
]

export const EVAL_SENTENCES = RAW.map((s) => ({ ...s, text: stripFurigana(s.ruby) }))
