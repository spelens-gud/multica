-- Archived agent groups should not reserve their former display name.
-- The UI delete action archives a group, so uniqueness must only apply to
-- active groups.

ALTER TABLE agent_group
    DROP CONSTRAINT IF EXISTS agent_group_workspace_id_name_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_group_active_name_unique
    ON agent_group(workspace_id, name)
    WHERE status = 'active';
