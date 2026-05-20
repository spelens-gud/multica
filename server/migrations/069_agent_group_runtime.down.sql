DROP TABLE IF EXISTS agent_delegation;
DROP TABLE IF EXISTS agent_group_message;
DROP TABLE IF EXISTS agent_group_thread;
DROP TABLE IF EXISTS agent_group_link;
DROP TABLE IF EXISTS agent_group_member;
DROP TABLE IF EXISTS agent_group;

ALTER TABLE agent_session DROP CONSTRAINT IF EXISTS agent_session_kind_check;
ALTER TABLE agent_session
    ADD CONSTRAINT agent_session_kind_check
    CHECK (kind IN ('main', 'issue_task', 'chat', 'a2a', 'subagent', 'heartbeat'));

ALTER TABLE issue DROP CONSTRAINT IF EXISTS issue_assignee_type_check;
ALTER TABLE issue
    ADD CONSTRAINT issue_assignee_type_check
    CHECK (assignee_type IN ('member', 'agent'));
