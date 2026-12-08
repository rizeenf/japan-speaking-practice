-- name: CreateAttempt :one
INSERT INTO attempts (
    user_id, material_id, target, transcript, transcript_kana,
    accuracy, completeness, fluency, total, xp_earned, stt_engine
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: ListAttemptsByUser :many
SELECT * FROM attempts
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2;
