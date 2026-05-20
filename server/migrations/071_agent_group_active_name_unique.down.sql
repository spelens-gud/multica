DROP INDEX IF EXISTS idx_agent_group_active_name_unique;

ALTER TABLE agent_group
    ADD CONSTRAINT agent_group_workspace_id_name_key UNIQUE (workspace_id, name);
