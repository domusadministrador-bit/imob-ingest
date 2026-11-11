-- name: CreateProbeRequest :exec
INSERT INTO probe_requests (
    requested_at, uf, url, source_ip, http_status, bytes,
    content_type, blocked, valid, latency_ms, error
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
);

-- name: GetLastProbeBlock :one
SELECT requested_at
FROM probe_requests
WHERE blocked
ORDER BY requested_at DESC
LIMIT 1;

-- name: ListProbedUFs :many
SELECT DISTINCT uf
FROM probe_requests
WHERE requested_at >= sqlc.arg(from_time) AND requested_at < sqlc.arg(to_time)
ORDER BY uf;

-- name: ListProbeRequests :many
SELECT *
FROM probe_requests
ORDER BY requested_at, id;
