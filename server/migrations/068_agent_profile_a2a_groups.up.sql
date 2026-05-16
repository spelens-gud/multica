-- Agent profile, workspace, session registry, and A2A runtime foundations.
--
-- This migration intentionally excludes Agent Group / Team Runtime tables.

CREATE TABLE agent_profile_file (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL CHECK (
        file_name IN (
            'AGENTS.md',
            'SOUL.md',
            'TOOLS.md',
            'USER.md',
            'IDENTITY.md',
            'HEARTBEAT.md'
        )
    ),
    content TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (agent_id, file_name)
);

CREATE INDEX idx_agent_profile_file_workspace
    ON agent_profile_file (workspace_id, agent_id);

CREATE TABLE agent_profile_file_revision (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_file_id UUID NOT NULL REFERENCES agent_profile_file(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL CHECK (
        file_name IN (
            'AGENTS.md',
            'SOUL.md',
            'TOOLS.md',
            'USER.md',
            'IDENTITY.md',
            'HEARTBEAT.md'
        )
    ),
    content TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_agent_profile_file_revision_file
    ON agent_profile_file_revision (profile_file_id, created_at DESC);

CREATE INDEX idx_agent_profile_file_revision_agent
    ON agent_profile_file_revision (workspace_id, agent_id, file_name, created_at DESC);

CREATE TABLE agent_workspace (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'materialized', 'stale', 'error')),
    desired_state JSONB NOT NULL DEFAULT '{}',
    materialized_state JSONB NOT NULL DEFAULT '{}',
    last_materialized_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (agent_id)
);

CREATE INDEX idx_agent_workspace_workspace
    ON agent_workspace (workspace_id, status);

CREATE TABLE agent_session (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agent(id) ON DELETE CASCADE,
    parent_session_id UUID REFERENCES agent_session(id) ON DELETE SET NULL,
    session_key TEXT NOT NULL,
    kind TEXT NOT NULL
        CHECK (kind IN ('main', 'issue_task', 'chat', 'a2a', 'subagent', 'heartbeat')),
    status TEXT NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'idle', 'running', 'completed', 'failed', 'cancelled', 'archived')),
    issue_id UUID REFERENCES issue(id) ON DELETE SET NULL,
    chat_session_id UUID REFERENCES chat_session(id) ON DELETE SET NULL,
    task_id UUID REFERENCES agent_task_queue(id) ON DELETE SET NULL,
    runtime_id UUID REFERENCES agent_runtime(id) ON DELETE SET NULL,
    external_session_id TEXT,
    work_dir TEXT,
    routing_context JSONB NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    last_active_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, session_key)
);

CREATE INDEX idx_agent_session_agent
    ON agent_session (workspace_id, agent_id, status, updated_at DESC);

CREATE INDEX idx_agent_session_parent
    ON agent_session (parent_session_id);

CREATE INDEX idx_agent_session_issue
    ON agent_session (workspace_id, issue_id, updated_at DESC)
    WHERE issue_id IS NOT NULL;

CREATE INDEX idx_agent_session_task
    ON agent_session (task_id)
    WHERE task_id IS NOT NULL;

CREATE TABLE agent_session_message (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    source_session_id UUID REFERENCES agent_session(id) ON DELETE SET NULL,
    target_session_id UUID NOT NULL REFERENCES agent_session(id) ON DELETE CASCADE,
    source_agent_id UUID REFERENCES agent(id) ON DELETE SET NULL,
    target_agent_id UUID REFERENCES agent(id) ON DELETE SET NULL,
    message_type TEXT NOT NULL DEFAULT 'message'
        CHECK (message_type IN ('message', 'request', 'reply', 'result', 'system')),
    content TEXT NOT NULL DEFAULT '',
    payload JSONB NOT NULL DEFAULT '{}',
    provenance JSONB NOT NULL DEFAULT '{}',
    status TEXT NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'delivered', 'read', 'failed', 'cancelled')),
    idempotency_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    delivered_at TIMESTAMPTZ,
    UNIQUE (workspace_id, idempotency_key)
);

CREATE INDEX idx_agent_session_message_target
    ON agent_session_message (target_session_id, created_at);

CREATE INDEX idx_agent_session_message_source
    ON agent_session_message (source_session_id, created_at)
    WHERE source_session_id IS NOT NULL;

CREATE INDEX idx_agent_session_message_status
    ON agent_session_message (workspace_id, target_agent_id, status, created_at)
    WHERE target_agent_id IS NOT NULL;
