-- Jumlah XP yang sudah didapat dari satu materi dalam rentang waktu
-- (satu hari di zona waktu user). Dipakai untuk anti-farming.
-- name: MaterialXPBetween :one
SELECT coalesce(sum(xp_earned), 0)::int
FROM attempts
WHERE user_id = $1 AND material_id = $2
  AND created_at >= @day_start AND created_at < @day_end;

-- name: AddDailyActivity :exec
INSERT INTO daily_activity (user_id, date, attempts, xp)
VALUES ($1, $2, 1, $3)
ON CONFLICT (user_id, date) DO UPDATE SET
    attempts = daily_activity.attempts + 1,
    xp       = daily_activity.xp + EXCLUDED.xp;

-- Hari bolong yang ditebus coin: dihitung aktif walau tanpa attempt.
-- name: RepairDay :exec
INSERT INTO daily_activity (user_id, date, repaired)
VALUES ($1, $2, true)
ON CONFLICT (user_id, date) DO UPDATE SET repaired = true;

-- Semua hari aktif, terbaru dulu. Streak dihitung dari sini di Go.
-- name: ActiveDates :many
SELECT date FROM daily_activity
WHERE user_id = $1 AND (attempts > 0 OR repaired)
ORDER BY date DESC;

-- name: UpdateUserStats :exec
UPDATE user_stats SET
    xp = $2, level = $3, coins = $4,
    current_streak = $5, longest_streak = $6, last_active_date = $7
WHERE user_id = $1;

-- name: CountAttempts :one
SELECT count(*)::int FROM attempts WHERE user_id = $1;

-- Memberi badge. Mengembalikan 1 baris kalau badge BARU didapat,
-- 0 baris kalau user sudah punya (ON CONFLICT DO NOTHING).
-- name: AwardBadge :many
WITH ins AS (
    INSERT INTO user_badges (user_id, badge_code) VALUES ($1, $2)
    ON CONFLICT DO NOTHING
    RETURNING badge_code
)
SELECT b.code, b.name, b.description
FROM ins JOIN badges b ON b.code = ins.badge_code;

-- Semua badge + kapan didapat (NULL = belum).
-- name: ListBadges :many
SELECT b.code, b.name, b.description, ub.earned_at
FROM badges b
LEFT JOIN user_badges ub ON ub.badge_code = b.code AND ub.user_id = $1
ORDER BY b.sort;
