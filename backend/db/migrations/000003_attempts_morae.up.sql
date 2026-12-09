-- Hasil per mora (ok/wrong/missing) disimpan supaya riwayat bisa
-- menampilkan ulang mora mana yang salah tanpa menilai ulang audio.
ALTER TABLE attempts ADD COLUMN morae JSONB NOT NULL DEFAULT '[]';

-- Untuk skor terbaik per materi (GET /api/practice/best) dan cek rekor.
CREATE INDEX attempts_user_material_idx ON attempts (user_id, material_id);
