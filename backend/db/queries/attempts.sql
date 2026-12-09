-- name: CreateAttempt :one
INSERT INTO attempts (
    user_id, material_id, target, transcript, transcript_kana,
    accuracy, completeness, fluency, total, xp_earned, stt_engine, morae
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: ListAttemptsByUser :many
SELECT * FROM attempts
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- Kunci baris user_stats sampai transaksi selesai. Dua attempt paralel
-- dari user yang sama jadi antre, sehingga cek "rekor baru" tidak balapan.
-- name: LockUserStats :one
SELECT user_id FROM user_stats WHERE user_id = $1 FOR UPDATE;

-- name: MaterialBest :one
SELECT count(*)::int AS attempts, coalesce(max(total), 0)::float8 AS best_total
FROM attempts
WHERE user_id = $1 AND material_id = $2;

-- Tanggal aktif dihitung di zona waktu user (dipakai streak di fase game).
-- name: TouchLastActive :exec
UPDATE user_stats s
SET last_active_date = (now() AT TIME ZONE u.timezone)::date
FROM users u
WHERE u.id = s.user_id AND s.user_id = $1;

-- name: BestPerMaterial :many
SELECT m.id AS material_id, m.jlpt_level, m.kind, m.text, m.ruby,
       round(max(a.total)::numeric, 1)::float8 AS best_total,
       count(*)::int AS attempts,
       max(a.created_at)::timestamptz AS last_at
FROM attempts a
JOIN materials m ON m.id = a.material_id
WHERE a.user_id = $1
GROUP BY m.id
ORDER BY last_at DESC;

-- Ringkasan per hari, 7 hari terakhir (termasuk hari ini) di zona waktu user.
-- name: DailyStats :many
SELECT (a.created_at AT TIME ZONE u.timezone)::date AS day,
       count(*)::int AS attempts,
       round(avg(a.total)::numeric, 1)::float8 AS avg_total,
       round(max(a.total)::numeric, 1)::float8 AS best_total
FROM attempts a
JOIN users u ON u.id = a.user_id
WHERE a.user_id = $1
  AND a.created_at >= (((now() AT TIME ZONE u.timezone)::date - 6) AT TIME ZONE u.timezone)
GROUP BY day
ORDER BY day;
