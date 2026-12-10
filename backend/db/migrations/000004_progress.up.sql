-- Aktivitas per hari (tanggal di zona waktu user). Dasar perhitungan streak:
-- satu hari dihitung aktif kalau attempts > 0 atau sudah ditambal (repaired).
CREATE TABLE daily_activity (
    user_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date     DATE NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    xp       INT NOT NULL DEFAULT 0,
    repaired BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (user_id, date)
);

-- Katalog badge. Syarat tiap badge dicek di kode Go (internal/progress).
CREATE TABLE badges (
    code        TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    sort        INT NOT NULL DEFAULT 0
);

INSERT INTO badges (code, name, description, sort) VALUES
    ('first_90',     'Skor 90+ pertama', 'Mendapat skor total 90 atau lebih untuk pertama kali', 1),
    ('streak_7',     'Streak 7 hari',    'Berlatih 7 hari berturut-turut',                      2),
    ('attempts_100', '100 attempt',      'Menyelesaikan 100 attempt latihan',                   3);

CREATE TABLE user_badges (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    badge_code TEXT NOT NULL REFERENCES badges(code),
    earned_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, badge_code)
);

-- Isi daily_activity dari attempt yang sudah ada supaya streak lama terbaca.
INSERT INTO daily_activity (user_id, date, attempts)
SELECT a.user_id, (a.created_at AT TIME ZONE u.timezone)::date, count(*)
FROM attempts a
JOIN users u ON u.id = a.user_id
GROUP BY 1, 2;
