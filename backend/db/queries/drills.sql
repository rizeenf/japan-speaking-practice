-- Membuat drill (tanggal, level) kalau belum ada: `size` kalimat dari level
-- itu, urutan acak tapi deterministik per tanggal (md5 id + tanggal).
-- HAVING count(*) > 0: tidak membuat drill kosong kalau belum ada materi.
-- ON CONFLICT DO NOTHING: dua request bersamaan tetap menghasilkan satu drill.
-- name: CreateDailyDrill :exec
INSERT INTO daily_drills (date, jlpt_level, material_ids)
SELECT @drill_date::date, @jlpt_level::smallint, array_agg(s.id ORDER BY s.ord)::bigint[]
FROM (
    SELECT m.id, md5(m.id::text || to_char(@drill_date::date, 'YYYY-MM-DD')) AS ord
    FROM materials m
    WHERE m.jlpt_level = @jlpt_level::smallint AND m.kind = 'sentence'
    ORDER BY ord
    LIMIT @size::int
) s
HAVING count(*) > 0
ON CONFLICT DO NOTHING;

-- name: GetDailyDrill :one
SELECT * FROM daily_drills WHERE date = $1 AND jlpt_level = $2;

-- Drill hari itu yang memuat materi tertentu (maksimal satu, karena satu
-- materi hanya punya satu level).
-- name: DrillContaining :one
SELECT * FROM daily_drills
WHERE date = @drill_date AND material_ids @> ARRAY[@material_id::bigint];

-- name: MaterialsByIDs :many
SELECT * FROM materials WHERE id = ANY(@ids::bigint[]);

-- Skor terbaik per materi dalam rentang waktu (satu hari di zona user).
-- name: BestTotalsBetween :many
SELECT material_id::bigint AS material_id, max(total)::float8 AS best_total
FROM attempts
WHERE user_id = @user_id AND material_id = ANY(@ids::bigint[])
  AND created_at >= @day_start AND created_at < @day_end
GROUP BY material_id;

-- Mengembalikan 1 kalau baru selesai, 0 kalau sudah pernah.
-- name: CompleteDrill :execrows
INSERT INTO drill_completions (user_id, date, jlpt_level, coins)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING;

-- name: DrillCompletionsOn :many
SELECT * FROM drill_completions
WHERE user_id = $1 AND date = $2
ORDER BY completed_at;
