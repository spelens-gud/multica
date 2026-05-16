-- Agent Group / Team Runtime
-- Adds persisted team definitions, internal group threads/messages, and
-- delegation audit records. Issue assignees can now target an agent group.

ALTER TABLE issue DROP CONSTRAINT IF EXISTS issue_assignee_type_check;
ALTER TABLE issue
    ADD CONSTRAINT issue_assignee_type_check
    CHECK (assignee_type IN ('member', 'agent', 'agent_group'));

ALTER TABLE agent_session DROP CONSTRAINT IF EXISTS agent_session_kind_check;
ALTER TABLE agent_session
    ADD CONSTRAINT agent_session_kind_check
    CHECK (kind IN ('main', 'issue_task', 'chat', 'a2a', 'subagent', 'heartbeat', 'group_thread', 'delegation'));

CREATE TABLE agent_group (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    avatar_url TEXT,
    coordinator_agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE RESTRICT,
    coordination_mode TEXT NOT NULL DEFAULT 'coordinator'
        CHECK (coordination_mode IN ('coordinator', 'round_robin', 'parallel_review')),
    delegation_policy JSONB NOT NULL DEFAULT '{}'::jsonb,
    max_depth INTEGER NOT NULL DEFAULT 2 CHECK (max_depth >= 0),
    max_parallel INTEGER NOT NULL DEFAULT 4 CHECK (max_parallel > 0),
    timeout_seconds INTEGER NOT NULL DEFAULT 0 CHECK (timeout_seconds >= 0),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    created_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    archived_at TIMESTAMPTZ,
    archived_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, name)
);

CREATE INDEX idx_agent_group_workspace_status ON agent_group(workspace_id, status, created_at);
CREATE INDEX idx_agent_group_coordinator ON agent_group(coordinator_agent_id);

CREATE TABLE agent_group_member (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'member'
        CHECK (role IN ('coordinator', 'member', 'reviewer', 'observer')),
    position INTEGER NOT NULL DEFAULT 0,
    instructions TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (group_id, agent_id)
);

CREATE INDEX idx_agent_group_member_group ON agent_group_member(group_id, position, created_at);
CREATE INDEX idx_agent_group_member_agent ON agent_group_member(agent_id);

CREATE TABLE agent_group_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    source_group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    target_group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    link_type TEXT NOT NULL DEFAULT 'delegate'
        CHECK (link_type IN ('consult', 'delegate', 'both')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (source_group_id, target_group_id),
    CHECK (source_group_id <> target_group_id)
);

CREATE INDEX idx_agent_group_link_source ON agent_group_link(source_group_id, status);
CREATE INDEX idx_agent_group_link_target ON agent_group_link(target_group_id, status);

CREATE TABLE agent_group_thread (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    issue_id UUID REFERENCES issue(id) ON DELETE SET NULL,
    parent_session_id UUID REFERENCES agent_session(id) ON DELETE SET NULL,
    title TEXT NOT NULL DEFAULT '',
    objective TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'running', 'completed', 'failed', 'cancelled')),
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by_type TEXT NOT NULL DEFAULT 'system'
        CHECK (created_by_type IN ('member', 'agent', 'system')),
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_agent_group_thread_group ON agent_group_thread(group_id, status, created_at DESC);
CREATE INDEX idx_agent_group_thread_issue ON agent_group_thread(issue_id);

CREATE TABLE agent_group_message (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    thread_id UUID NOT NULL REFERENCES agent_group_thread(id) ON DELETE CASCADE,
    source_type TEXT NOT NULL DEFAULT 'system'
        CHECK (source_type IN ('system', 'agent', 'group', 'member')),
    source_agent_id UUID REFERENCES agent(id) ON DELETE SET NULL,
    source_group_id UUID REFERENCES agent_group(id) ON DELETE SET NULL,
    message_type TEXT NOT NULL DEFAULT 'message'
        CHECK (message_type IN ('message', 'request', 'result', 'system', 'decision')),
    content TEXT NOT NULL DEFAULT '',
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    provenance JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_agent_group_message_thread ON agent_group_message(thread_id, created_at);

CREATE TABLE agent_delegation (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    source_group_id UUID REFERENCES agent_group(id) ON DELETE SET NULL,
    target_group_id UUID REFERENCES agent_group(id) ON DELETE SET NULL,
    source_thread_id UUID REFERENCES agent_group_thread(id) ON DELETE SET NULL,
    target_thread_id UUID REFERENCES agent_group_thread(id) ON DELETE SET NULL,
    source_session_id UUID REFERENCES agent_session(id) ON DELETE SET NULL,
    target_session_id UUID REFERENCES agent_session(id) ON DELETE SET NULL,
    requester_agent_id UUID REFERENCES agent(id) ON DELETE SET NULL,
    coordinator_agent_id UUID REFERENCES agent(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'completed', 'failed', 'cancelled')),
    prompt TEXT NOT NULL DEFAULT '',
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    depth INTEGER NOT NULL DEFAULT 0 CHECK (depth >= 0),
    timeout_seconds INTEGER NOT NULL DEFAULT 0 CHECK (timeout_seconds >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_agent_delegation_source_thread ON agent_delegation(source_thread_id, status);
CREATE INDEX idx_agent_delegation_target_thread ON agent_delegation(target_thread_id, status);
CREATE INDEX idx_agent_delegation_target_group ON agent_delegation(target_group_id, status);
