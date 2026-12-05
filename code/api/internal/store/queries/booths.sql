-- name: ListBooths :many
SELECT * FROM booths ORDER BY id;

-- name: GetBooth :one
SELECT * FROM booths WHERE id = $1;

-- name: CreateBooth :one
INSERT INTO booths (token, question, accepted_answers, flag, presentation)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateBooth :one
UPDATE booths
SET question = $2, accepted_answers = $3, flag = $4,
    presentation = $5, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteBooth :execrows
DELETE FROM booths WHERE id = $1;
