DROP INDEX IF EXISTS idx_chat_session_agent_group;

ALTER TABLE chat_session
    DROP COLUMN IF EXISTS agent_group_id,
    DROP COLUMN IF EXISTS target_type;
