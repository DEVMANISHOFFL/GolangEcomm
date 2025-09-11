-- name: CreateUser :one
INSERT INTO users (
    email,password_hash,role,is_active,created_at,updated_at
) VALUES (
    $1, $2, $3, true, now(), now()
)
RETURNING id, email, role, is_active, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, role, is_active, email_verified, created_at, updated_at,password_changed_at
FROM users
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, password_hash, role, is_active, email_verified ,created_at ,updated_at ,password_changed_at
FROM users
WHERE id = $1
LIMIT 1;