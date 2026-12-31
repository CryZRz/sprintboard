-- name: CreateTask :one
INSERT INTO Tasks (
    project_id,
    title,
    description,
    status,
    created_by
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM Tasks WHERE id = $1 LIMIT 1;

-- name: ListTaskByProject :many
SELECT * FROM Tasks 
WHERE project_id = $1 
ORDER BY created_at ASC;

-- name: UpdateTask :one
UPDATE Tasks
SET
    title = COALESCE($2, title),
    description = COALESCE($3, description),
    status = COALESCE($4, status),
    assignee_id = COALESCE($5, assignee_id),
    updated_at = NOW()
WHERE id = $1
RETURNING *;