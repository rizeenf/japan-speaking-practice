-- Insert atau update berdasarkan (kind, text). audio_path tidak disentuh
-- di sini; diisi terpisah lewat SetMaterialAudio setelah audio dibuat.
-- name: UpsertMaterial :one
INSERT INTO materials (jlpt_level, kind, text, ruby, kana, meaning_id, tags)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (kind, text) DO UPDATE SET
    jlpt_level = EXCLUDED.jlpt_level,
    ruby       = EXCLUDED.ruby,
    kana       = EXCLUDED.kana,
    meaning_id = EXCLUDED.meaning_id,
    tags       = EXCLUDED.tags
RETURNING *;

-- name: SetMaterialAudio :exec
UPDATE materials SET audio_path = $2 WHERE id = $1;

-- name: GetMaterial :one
SELECT * FROM materials WHERE id = $1;

-- Filter opsional: NULL berarti semua level / semua jenis.
-- name: ListMaterials :many
SELECT * FROM materials
WHERE (sqlc.narg(jlpt_level)::smallint IS NULL OR jlpt_level = sqlc.narg(jlpt_level))
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind))
ORDER BY jlpt_level DESC, id
LIMIT $1;
