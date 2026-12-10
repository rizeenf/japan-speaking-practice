-- Soal placement: `per_level` kalimat acak dari tiap level, urut N5 → N1.
-- name: PickPlacementMaterials :many
SELECT id, jlpt_level FROM (
    SELECT m.id, m.jlpt_level,
           row_number() OVER (PARTITION BY m.jlpt_level ORDER BY random()) AS rn
    FROM materials m
    WHERE m.kind = 'sentence'
) s
WHERE s.rn <= @per_level::int
ORDER BY s.jlpt_level DESC, s.rn;

-- name: CreatePlacementTest :one
INSERT INTO placement_tests (user_id, material_ids)
VALUES ($1, $2)
RETURNING *;

-- name: GetPlacementTest :one
SELECT * FROM placement_tests WHERE id = $1 AND user_id = $2;

-- name: LatestPlacementTest :one
SELECT * FROM placement_tests
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: UpsertPlacementAnswer :exec
INSERT INTO placement_answers (test_id, material_id, total)
VALUES ($1, $2, $3)
ON CONFLICT (test_id, material_id) DO UPDATE SET
    total = EXCLUDED.total,
    created_at = now();

-- name: PlacementAnswers :many
SELECT * FROM placement_answers WHERE test_id = $1;

-- Hanya menyelesaikan tes yang belum selesai; 0 baris = sudah selesai.
-- name: FinishPlacementTest :execrows
UPDATE placement_tests
SET result_level = $2, level_avgs = $3, finished_at = now()
WHERE id = $1 AND finished_at IS NULL;

-- name: SetUserJLPTLevel :exec
UPDATE users SET jlpt_level = $2 WHERE id = $1;
