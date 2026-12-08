-- Teks dengan markup furigana 漢字{かな} untuk tampilan. Kolom text
-- tetap berisi teks polos (tanpa markup) yang dipakai sebagai target skor.
ALTER TABLE materials ADD COLUMN ruby TEXT NOT NULL DEFAULT '';

-- Seeder memakai (kind, text) sebagai kunci upsert, jadi seed bisa diulang.
CREATE UNIQUE INDEX materials_kind_text_idx ON materials (kind, text);
