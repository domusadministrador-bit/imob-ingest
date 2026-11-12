-- name: CountLoginCodesSince :one
SELECT count(*)::int FROM login_codes WHERE email = $1 AND created_at >= sqlc.arg(since);

-- name: CreateLoginCode :exec
INSERT INTO login_codes (email, code_hash, expires_at) VALUES ($1, $2, $3);

-- O código mais recente ainda válido do e-mail. Pedir um código novo invalida os anteriores
-- na prática, porque só o mais recente é conferido.
-- name: GetLatestLoginCode :one
SELECT id, code_hash, attempts FROM login_codes
WHERE email = $1 AND used_at IS NULL AND expires_at > sqlc.arg(now)
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: AddLoginCodeAttempt :exec
UPDATE login_codes SET attempts = attempts + 1 WHERE id = $1;

-- Uso único: duas conferências ao mesmo tempo, só uma marca o código.
-- name: UseLoginCode :execrows
UPDATE login_codes SET used_at = $2 WHERE id = $1 AND used_at IS NULL;

-- name: GetUserByEmail :one
SELECT id FROM users WHERE email = $1;

-- Dois primeiros logins ao mesmo tempo: só um cria; o outro não recebe linha e lê o usuário.
-- name: CreateUser :one
INSERT INTO users (email) VALUES ($1) ON CONFLICT (email) DO NOTHING RETURNING id;

-- name: CreateOrg :one
INSERT INTO orgs (kind, name, created_by) VALUES ($1, $2, $3) RETURNING id;

-- name: CreateMembership :exec
INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, $3);

-- Organização pessoal do usuário: a ativa depois do login, enquanto não há troca de organização.
-- name: GetPersonalOrg :one
SELECT o.id FROM orgs o JOIN memberships m ON m.org_id = o.id
WHERE m.user_id = $1 AND o.kind = 'personal'
ORDER BY o.created_at
LIMIT 1;

-- name: GetMe :one
SELECT u.id AS user_id, u.email, coalesce(u.name, '')::text AS name,
       o.id AS org_id, o.kind AS org_kind, o.name AS org_name, m.role
FROM users u
JOIN memberships m ON m.user_id = u.id
JOIN orgs o ON o.id = m.org_id
WHERE u.id = sqlc.arg(user_id) AND o.id = sqlc.arg(org_id);
