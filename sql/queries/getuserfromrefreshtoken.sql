-- name: GetUserFromRefreshToken :one
SELECT rt.token, rt.user_id FROM refresh_tokens as rt
JOIN users as u ON u.id = rt.user_id
WHERE (rt.token = $1) AND (expires_at > NOW()) AND (revoked_at IS NULL);
