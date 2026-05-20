-- Let the existing chat surface target either a single agent or an agent
-- group. Group chats still use agent_id as the coordinator runtime target,
-- while agent_group_id identifies the composite agent visible to users.

ALTER TABLE chat_session
    ADD COLUMN target_type TEXT NOT NULL DEFAULT 'agent'
        CHECK (target_type IN ('agent', 'agent_group')),
    ADD COLUMN agent_group_id UUID REFERENCES agent_group(id) ON DELETE SET NULL;

CREATE INDEX idx_chat_session_agent_group ON chat_session(agent_group_id)
    WHERE agent_group_id IS NOT NULL;
