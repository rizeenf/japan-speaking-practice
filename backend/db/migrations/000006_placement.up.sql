-- Level JLPT user hasil placement test. NULL = belum pernah ikut placement.
ALTER TABLE users ADD COLUMN jlpt_level SMALLINT CHECK (jlpt_level BETWEEN 1 AND 5);

-- Satu placement test. Soal dibekukan di material_ids (urut N5 → N1) supaya
-- jawaban hanya diterima untuk soal tes ini. result_level/level_avgs diisi
-- saat selesai (finished_at NOT NULL).
CREATE TABLE placement_tests (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    material_ids BIGINT[] NOT NULL,
    result_level SMALLINT CHECK (result_level BETWEEN 1 AND 5),
    level_avgs   JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at  TIMESTAMPTZ
);
CREATE INDEX placement_tests_user_idx ON placement_tests (user_id, created_at DESC);

-- Skor per soal. Mengulang soal menimpa skor lama (yang terakhir berlaku).
CREATE TABLE placement_answers (
    test_id     BIGINT NOT NULL REFERENCES placement_tests(id) ON DELETE CASCADE,
    material_id BIGINT NOT NULL REFERENCES materials(id) ON DELETE CASCADE,
    total       REAL NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (test_id, material_id)
);
