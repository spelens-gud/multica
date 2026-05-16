-- name: ListAgentGroups :many
SELECT * FROM agent_group
WHERE workspace_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC;

-- name: GetAgentGroup :one
SELECT * FROM agent_group
WHERE id = $1;

-- name: GetAgentGroupInWorkspace :one
SELECT * FROM agent_group
WHERE id = $1 AND workspace_id = $2;

-- name: CreateAgentGroup :one
INSERT INTO agent_group (
    workspace_id, name, description, avatar_url, coordinator_agent_id,
    coordination_mode, delegation_policy, max_depth, max_parallel,
    timeout_seconds, created_by
) VALUES (
    $1, $2, COALESCE(sqlc.narg('description'), ''), sqlc.narg('avatar_url'),
    $3, COALESCE(sqlc.narg('coordination_mode'), 'coordinator'),
    COALESCE(sqlc.narg('delegation_policy')::jsonb, '{}'::jsonb),
    COALESCE(sqlc.narg('max_depth')::integer, 2),
    COALESCE(sqlc.narg('max_parallel')::integer, 4),
    COALESCE(sqlc.narg('timeout_seconds')::integer, 0),
    sqlc.narg('created_by')
)
RETURNING *;

-- name: UpdateAgentGroup :one
UPDATE agent_group SET
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    avatar_url = COALESCE(sqlc.narg('avatar_url'), avatar_url),
    coordinator_agent_id = COALESCE(sqlc.narg('coordinator_agent_id'), coordinator_agent_id),
    coordination_mode = COALESCE(sqlc.narg('coordination_mode'), coordination_mode),
    delegation_policy = COALESCE(sqlc.narg('delegation_policy')::jsonb, delegation_policy),
    max_depth = COALESCE(sqlc.narg('max_depth')::integer, max_depth),
    max_parallel = COALESCE(sqlc.narg('max_parallel')::integer, max_parallel),
    timeout_seconds = COALESCE(sqlc.narg('timeout_seconds')::integer, timeout_seconds),
    status = COALESCE(sqlc.narg('status'), status),
    updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: ArchiveAgentGroup :one
UPDATE agent_group SET
    status = 'archived',
    archived_at = now(),
    archived_by = $3,
    updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: ListAgentGroupsByAgent :many
SELECT g.*
FROM agent_group g
JOIN agent_group_member m ON m.group_id = g.id
WHERE g.workspace_id = $1
  AND m.agent_id = $2
  AND g.status <> 'archived'
ORDER BY g.created_at DESC;

-- name: ListAgentGroupMembers :many
SELECT * FROM agent_group_member
WHERE workspace_id = $1 AND group_id = $2
ORDER BY position ASC, created_at ASC;

-- name: UpsertAgentGroupMember :one
INSERT INTO agent_group_member (
    workspace_id, group_id, agent_id, role, position, instructions, metadata
) VALUES (
    $1, $2, $3, COALESCE(sqlc.narg('role'), 'member'),
    COALESCE(sqlc.narg('position')::integer, 0),
    COALESCE(sqlc.narg('instructions'), ''),
    COALESCE(sqlc.narg('metadata')::jsonb, '{}'::jsonb)
)
ON CONFLICT (group_id, agent_id) DO UPDATE SET
    role = EXCLUDED.role,
    position = EXCLUDED.position,
    instructions = EXCLUDED.instructions,
    metadata = EXCLUDED.metadata,
    updated_at = now()
RETURNING *;

-- name: DeleteAgentGroupMember :exec
DELETE FROM agent_group_member
WHERE workspace_id = $1 AND group_id = $2 AND agent_id = $3;

-- name: ListAgentGroupLinks :many
SELECT * FROM agent_group_link
WHERE workspace_id = $1 AND source_group_id = $2
ORDER BY created_at ASC;

-- name: UpsertAgentGroupLink :one
INSERT INTO agent_group_link (
    workspace_id, source_group_id, target_group_id, link_type, status, metadata
) VALUES (
    $1, $2, $3, COALESCE(sqlc.narg('link_type'), 'delegate'),
    COALESCE(sqlc.narg('status'), 'active'),
    COALESCE(sqlc.narg('metadata')::jsonb, '{}'::jsonb)
)
ON CONFLICT (source_group_id, target_group_id) DO UPDATE SET
    link_type = EXCLUDED.link_type,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = now()
RETURNING *;

-- name: DeleteAgentGroupLink :exec
DELETE FROM agent_group_link
WHERE workspace_id = $1 AND source_group_id = $2 AND target_group_id = $3;

-- name: CreateAgentGroupThread :one
INSERT INTO agent_group_thread (
    workspace_id, group_id, issue_id, parent_session_id, title, objective,
    status, metadata, created_by_type, created_by_id
) VALUES (
    $1, $2, sqlc.narg('issue_id'), sqlc.narg('parent_session_id'),
    COALESCE(sqlc.narg('title'), ''), COALESCE(sqlc.narg('objective'), ''),
    COALESCE(sqlc.narg('status'), 'open'),
    COALESCE(sqlc.narg('metadata')::jsonb, '{}'::jsonb),
    COALESCE(sqlc.narg('created_by_type'), 'system'),
    sqlc.narg('created_by_id')
)
RETURNING *;

-- name: GetAgentGroupThread :one
SELECT * FROM agent_group_thread
WHERE id = $1 AND workspace_id = $2;

-- name: DeleteAgentGroupThread :exec
DELETE FROM agent_group_thread
WHERE id = $1 AND workspace_id = $2;

-- name: ListAgentGroupThreads :many
SELECT * FROM agent_group_thread
WHERE workspace_id = $1
  AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
  AND (sqlc.narg('issue_id')::uuid IS NULL OR issue_id = sqlc.narg('issue_id')::uuid)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: UpdateAgentGroupThread :one
UPDATE agent_group_thread SET
    title = COALESCE(sqlc.narg('title'), title),
    objective = COALESCE(sqlc.narg('objective'), objective),
    status = COALESCE(sqlc.narg('status'), status),
    result = COALESCE(sqlc.narg('result')::jsonb, result),
    metadata = COALESCE(sqlc.narg('metadata')::jsonb, metadata),
    completed_at = CASE
        WHEN sqlc.narg('status')::text IN ('completed', 'failed', 'cancelled') THEN now()
        WHEN sqlc.narg('status')::text IN ('open', 'running') THEN NULL
        ELSE completed_at
    END,
    updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: CreateAgentGroupMessage :one
INSERT INTO agent_group_message (
    workspace_id, thread_id, source_type, source_agent_id, source_group_id,
    message_type, content, payload, provenance
) VALUES (
    $1, $2, COALESCE(sqlc.narg('source_type'), 'system'),
    sqlc.narg('source_agent_id'), sqlc.narg('source_group_id'),
    COALESCE(sqlc.narg('message_type'), 'message'), $3,
    COALESCE(sqlc.narg('payload')::jsonb, '{}'::jsonb),
    COALESCE(sqlc.narg('provenance')::jsonb, '{}'::jsonb)
)
RETURNING *;

-- name: ListAgentGroupMessages :many
SELECT * FROM agent_group_message
WHERE workspace_id = $1 AND thread_id = $2
ORDER BY created_at ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CreateAgentDelegation :one
INSERT INTO agent_delegation (
    workspace_id, source_group_id, target_group_id, source_thread_id,
    target_thread_id, source_session_id, target_session_id, requester_agent_id,
    coordinator_agent_id, status, prompt, metadata, depth, timeout_seconds
) VALUES (
    $1, sqlc.narg('source_group_id'), sqlc.narg('target_group_id'),
    sqlc.narg('source_thread_id'), sqlc.narg('target_thread_id'),
    sqlc.narg('source_session_id'), sqlc.narg('target_session_id'),
    sqlc.narg('requester_agent_id'), sqlc.narg('coordinator_agent_id'),
    COALESCE(sqlc.narg('status'), 'queued'), COALESCE(sqlc.narg('prompt'), ''),
    COALESCE(sqlc.narg('metadata')::jsonb, '{}'::jsonb),
    COALESCE(sqlc.narg('depth')::integer, 0),
    COALESCE(sqlc.narg('timeout_seconds')::integer, 0)
)
RETURNING *;

-- name: ListAgentDelegations :many
SELECT * FROM agent_delegation
WHERE workspace_id = $1
  AND (sqlc.narg('source_thread_id')::uuid IS NULL OR source_thread_id = sqlc.narg('source_thread_id')::uuid)
  AND (sqlc.narg('target_thread_id')::uuid IS NULL OR target_thread_id = sqlc.narg('target_thread_id')::uuid)
  AND (sqlc.narg('source_group_id')::uuid IS NULL OR source_group_id = sqlc.narg('source_group_id')::uuid)
  AND (sqlc.narg('target_group_id')::uuid IS NULL OR target_group_id = sqlc.narg('target_group_id')::uuid)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: GetAgentDelegation :one
SELECT * FROM agent_delegation
WHERE id = $1 AND workspace_id = $2;

-- name: UpdateAgentDelegation :one
UPDATE agent_delegation SET
    target_thread_id = COALESCE(sqlc.narg('target_thread_id'), target_thread_id),
    target_session_id = COALESCE(sqlc.narg('target_session_id'), target_session_id),
    status = COALESCE(sqlc.narg('status'), status),
    result = COALESCE(sqlc.narg('result')::jsonb, result),
    metadata = COALESCE(sqlc.narg('metadata')::jsonb, metadata),
    completed_at = CASE
        WHEN sqlc.narg('status')::text IN ('completed', 'failed', 'cancelled') THEN now()
        ELSE completed_at
    END,
    updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: ExpireTimedOutAgentDelegations :many
UPDATE agent_delegation SET
    status = 'failed',
    result = jsonb_build_object('reason', 'timeout'),
    completed_at = now(),
    updated_at = now()
WHERE status IN ('queued', 'running')
  AND timeout_seconds > 0
  AND created_at + make_interval(secs => timeout_seconds::double precision) < now()
RETURNING *;
