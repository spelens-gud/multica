-- name: CreateAgentSession :one
INSERT INTO agent_session (
    workspace_id,
    agent_id,
    parent_session_id,
    session_key,
    kind,
    status,
    issue_id,
    chat_session_id,
    task_id,
    runtime_id,
    external_session_id,
    work_dir,
    routing_context,
    metadata,
    last_active_at
) VALUES (
    $1,
    $2,
    sqlc.narg('parent_session_id'),
    $3,
    $4,
    COALESCE(sqlc.narg('status')::text, 'active'),
    sqlc.narg('issue_id'),
    sqlc.narg('chat_session_id'),
    sqlc.narg('task_id'),
    sqlc.narg('runtime_id'),
    sqlc.narg('external_session_id'),
    sqlc.narg('work_dir'),
    COALESCE(sqlc.narg('routing_context')::jsonb, '{}'),
    COALESCE(sqlc.narg('metadata')::jsonb, '{}'),
    COALESCE(sqlc.narg('last_active_at')::timestamptz, now())
)
RETURNING *;

-- name: GetAgentSession :one
SELECT * FROM agent_session
WHERE workspace_id = $1 AND id = $2;

-- name: GetAgentSessionByKey :one
SELECT * FROM agent_session
WHERE workspace_id = $1 AND session_key = $2;

-- name: ListAgentSessions :many
SELECT * FROM agent_session
WHERE workspace_id = $1
  AND (sqlc.narg('agent_id')::uuid IS NULL OR agent_id = sqlc.narg('agent_id')::uuid)
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text)
ORDER BY updated_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAgentSessionsByTask :many
SELECT * FROM agent_session
WHERE workspace_id = $1 AND task_id = $2
ORDER BY created_at ASC;

-- name: UpdateAgentSession :one
UPDATE agent_session SET
    status = COALESCE(sqlc.narg('status'), status),
    external_session_id = COALESCE(sqlc.narg('external_session_id'), external_session_id),
    work_dir = COALESCE(sqlc.narg('work_dir'), work_dir),
    routing_context = COALESCE(sqlc.narg('routing_context'), routing_context),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    last_active_at = COALESCE(sqlc.narg('last_active_at'), now()),
    updated_at = now()
WHERE workspace_id = $1 AND id = $2
RETURNING *;

-- name: CreateAgentSessionMessage :one
INSERT INTO agent_session_message (
    workspace_id,
    source_session_id,
    target_session_id,
    source_agent_id,
    target_agent_id,
    message_type,
    content,
    payload,
    provenance,
    status,
    idempotency_key
) VALUES (
    $1,
    sqlc.narg('source_session_id'),
    $2,
    sqlc.narg('source_agent_id'),
    sqlc.narg('target_agent_id'),
    COALESCE(sqlc.narg('message_type')::text, 'message'),
    $3,
    COALESCE(sqlc.narg('payload')::jsonb, '{}'),
    COALESCE(sqlc.narg('provenance')::jsonb, '{}'),
    COALESCE(sqlc.narg('status')::text, 'queued'),
    sqlc.narg('idempotency_key')
)
ON CONFLICT (workspace_id, idempotency_key) DO UPDATE SET
    idempotency_key = EXCLUDED.idempotency_key
RETURNING *;

-- name: ListAgentSessionMessages :many
SELECT * FROM agent_session_message
WHERE workspace_id = $1
  AND (source_session_id = $2 OR target_session_id = $2)
ORDER BY created_at ASC
LIMIT $3 OFFSET $4;

-- name: ListQueuedAgentSessionMessages :many
SELECT * FROM agent_session_message
WHERE workspace_id = $1
  AND target_agent_id = $2
  AND status = 'queued'
ORDER BY created_at ASC
LIMIT $3;

-- name: GetAgentSessionMessage :one
SELECT * FROM agent_session_message
WHERE workspace_id = $1 AND id = $2;

-- name: MarkAgentSessionMessageDelivered :one
UPDATE agent_session_message SET
    status = 'delivered',
    delivered_at = COALESCE(delivered_at, now())
WHERE workspace_id = $1
  AND id = $2
  AND status = 'queued'
RETURNING *;
