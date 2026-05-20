CREATE TABLE agent_group_instruction_file (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL CHECK (file_name IN ('GROUP.md')),
    content TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (group_id, file_name)
);

CREATE INDEX idx_agent_group_instruction_file_group
    ON agent_group_instruction_file (workspace_id, group_id);

CREATE TABLE agent_group_instruction_file_revision (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instruction_file_id UUID NOT NULL REFERENCES agent_group_instruction_file(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspace(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES agent_group(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL CHECK (file_name IN ('GROUP.md')),
    content TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_by UUID REFERENCES "user"(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_agent_group_instruction_file_revision_file
    ON agent_group_instruction_file_revision (instruction_file_id, created_at DESC);

CREATE INDEX idx_agent_group_instruction_file_revision_group
    ON agent_group_instruction_file_revision (workspace_id, group_id, file_name, created_at DESC);
