-- Drill harian: satu set materi per (tanggal, level JLPT), sama untuk semua
-- user. Dibuat saat pertama kali diminta, lalu dibekukan di sini supaya tidak
-- berubah walau materi baru ditambahkan di tengah hari.
CREATE TABLE daily_drills (
    date         DATE NOT NULL,
    jlpt_level   SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
    material_ids BIGINT[] NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (date, jlpt_level)
);
-- Mencari drill yang memuat materi tertentu (cek selesai setelah attempt).
CREATE INDEX daily_drills_materials_idx ON daily_drills USING GIN (material_ids);

-- Drill yang sudah diselesaikan user. coins = coin yang diberikan
-- (0 kalau hari itu sudah dapat coin dari drill level lain).
CREATE TABLE drill_completions (
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date         DATE NOT NULL,
    jlpt_level   SMALLINT NOT NULL,
    coins        INT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, date, jlpt_level),
    FOREIGN KEY (date, jlpt_level) REFERENCES daily_drills (date, jlpt_level)
);
