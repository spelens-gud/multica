-- name: ListAgentProfileFiles :many
SELECT * FROM agent_profile_file
WHERE workspace_id = $1 AND agent_id = $2
ORDER BY file_name ASC;

-- name: GetAgentProfileFile :one
SELECT * FROM agent_profile_file
WHERE workspace_id = $1 AND agent_id = $2 AND file_name = $3;

-- name: CreateAgentProfileFile :one
INSERT INTO agent_profile_file (
    workspace_id, agent_id, file_name, content, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, sqlc.narg('created_by'), sqlc.narg('updated_by')
)
RETURNING *;

-- name: UpdateAgentProfileFile :one
UPDATE agent_profile_file SET
    content = COALESCE(sqlc.narg('content'), content),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    updated_by = COALESCE(sqlc.narg('updated_by'), updated_by),
    updated_at = now()
WHERE workspace_id = $1 AND agent_id = $2 AND file_name = $3
RETURNING *;

-- name: UpsertAgentProfileFile :one
INSERT INTO agent_profile_file (
    workspace_id, agent_id, file_name, content, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, sqlc.narg('created_by'), sqlc.narg('updated_by')
)
ON CONFLICT (agent_id, file_name) DO UPDATE SET
    content = EXCLUDED.content,
    metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING *;

-- name: DeleteAgentProfileFile :exec
DELETE FROM agent_profile_file
WHERE workspace_id = $1 AND agent_id = $2 AND file_name = $3;

-- name: CreateAgentProfileFileRevision :one
INSERT INTO agent_profile_file_revision (
    profile_file_id, workspace_id, agent_id, file_name, content, metadata, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, sqlc.narg('created_by')
)
RETURNING *;

-- name: ListAgentProfileFileRevisions :many
SELECT * FROM agent_profile_file_revision
WHERE workspace_id = $1 AND agent_id = $2 AND file_name = $3
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: GetAgentProfileFileRevision :one
SELECT * FROM agent_profile_file_revision
WHERE workspace_id = $1 AND agent_id = $2 AND file_name = $3 AND id = $4;

-- name: GetAgentWorkspace :one
SELECT * FROM agent_workspace
WHERE workspace_id = $1 AND agent_id = $2;

-- name: UpsertAgentWorkspace :one
INSERT INTO agent_workspace (
    workspace_id, agent_id, status, desired_state, materialized_state, last_error
) VALUES (
    $1,
    $2,
    COALESCE(sqlc.narg('status')::text, 'pending'),
    COALESCE(sqlc.narg('desired_state')::jsonb, '{}'),
    COALESCE(sqlc.narg('materialized_state')::jsonb, '{}'),
    sqlc.narg('last_error')
)
ON CONFLICT (agent_id) DO UPDATE SET
    status = EXCLUDED.status,
    desired_state = EXCLUDED.desired_state,
    materialized_state = EXCLUDED.materialized_state,
    last_error = EXCLUDED.last_error,
    updated_at = now()
RETURNING *;

-- name: ReportAgentWorkspaceMaterialization :one
INSERT INTO agent_workspace (
    workspace_id,
    agent_id,
    status,
    materialized_state,
    last_materialized_at,
    last_error
) VALUES (
    $1,
    $2,
    $3,
    $4,
    CASE WHEN $3 = 'materialized' THEN now() ELSE NULL END,
    sqlc.narg('last_error')
)
ON CONFLICT (agent_id) DO UPDATE SET
    status = EXCLUDED.status,
    materialized_state = EXCLUDED.materialized_state,
    last_materialized_at = CASE
        WHEN EXCLUDED.status = 'materialized' THEN now()
        ELSE agent_workspace.last_materialized_at
    END,
    last_error = EXCLUDED.last_error,
    updated_at = now()
RETURNING *;
