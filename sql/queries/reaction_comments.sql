-- name: CreateReactionComment :one
INSERT INTO reaction_comments (reaction_id, user_id, body)
SELECT sqlc.arg(reaction_id), sqlc.arg(user_id), sqlc.arg(body)
WHERE EXISTS (SELECT 1 FROM user_reactions WHERE id = sqlc.arg(reaction_id))
RETURNING id, reaction_id, user_id, body, created_at, updated_at;

-- name: UpdateReactionComment :one
UPDATE reaction_comments
SET body = sqlc.arg(body), updated_at = NOW()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id, reaction_id, user_id, body, created_at, updated_at;

-- name: DeleteReactionComment :execrows
DELETE FROM reaction_comments
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: ListReactionComments :many
SELECT id, reaction_id, user_id, body, created_at, updated_at
FROM reaction_comments
WHERE reaction_id = sqlc.arg(reaction_id)
  AND (created_at, id) < (sqlc.arg(cursor_created_at), sqlc.arg(cursor_id)::UUID)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit);
