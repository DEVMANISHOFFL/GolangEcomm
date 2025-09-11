-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (user_id, token_hash, user_agent, ip, device_id, created_at,expires_at, revoked)
VALUES ($1, $2, $3, $4, $5, now(), $6, false);

-- name: FindRefreshTokenByHash :one
SELECT id, user_id, token_hash, user_agent, ip, device_id, created_at, expires_at, revoked
FROM refresh_tokens
WHERE token_hash = $1
LIMIT 1;

-- name: RevokeRefreshTokenByHash :exec
UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1;