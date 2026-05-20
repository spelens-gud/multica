-- name: ListAgentGroupInstructionFiles :many
SELECT * FROM agent_group_instruction_file
WHERE workspace_id = $1 AND group_id = $2
ORDER BY file_name ASC;

-- name: GetAgentGroupInstructionFile :one
SELECT * FROM agent_group_instruction_file
WHERE workspace_id = $1 AND group_id = $2 AND file_name = $3;

-- name: UpsertAgentGroupInstructionFile :one
INSERT INTO agent_group_instruction_file (
    workspace_id, group_id, file_name, content, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, sqlc.narg('created_by'), sqlc.narg('updated_by')
)
ON CONFLICT (group_id, file_name) DO UPDATE SET
    content = EXCLUDED.content,
    metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING *;

-- name: CreateAgentGroupInstructionFileRevision :one
INSERT INTO agent_group_instruction_file_revision (
    instruction_file_id, workspace_id, group_id, file_name, content, metadata, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, sqlc.narg('created_by')
)
RETURNING *;

-- name: ListAgentGroupInstructionFileRevisions :many
SELECT * FROM agent_group_instruction_file_revision
WHERE workspace_id = $1 AND group_id = $2 AND file_name = $3
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: GetAgentGroupInstructionFileRevision :one
SELECT * FROM agent_group_instruction_file_revision
WHERE workspace_id = $1 AND group_id = $2 AND file_name = $3 AND id = $4;
