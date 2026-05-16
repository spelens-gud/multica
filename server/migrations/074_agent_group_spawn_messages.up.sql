INSERT INTO agent_group_message (
    workspace_id,
    thread_id,
    source_type,
    source_agent_id,
    message_type,
    content,
    payload,
    provenance,
    created_at
)
SELECT
    (parent.context->>'workspace_id')::uuid,
    (parent.context->>'group_thread_id')::uuid,
    'agent',
    (child.context->>'source_agent_id')::uuid,
    'request',
    '@' || COALESCE(NULLIF(target.name, ''), child.agent_id::text) || ' 已委派：' ||
        CASE
            WHEN length(COALESCE(child.context->>'prompt', '')) > 240
                THEN left(child.context->>'prompt', 240) || '...'
            ELSE COALESCE(child.context->>'prompt', '')
        END,
    jsonb_build_object(
        'target_agent_id', child.agent_id::text,
        'target_agent_name', target.name,
        'task_id', child.id::text,
        'prompt', child.context->>'prompt'
    ),
    jsonb_build_object(
        'source', 'agent_session_spawn',
        'action', 'spawn',
        'task_id', child.id::text,
        'parent_task_id', parent.id::text,
        'source_session', child.context->>'source_session_id',
        'target_agent_id', child.agent_id::text
    ),
    child.created_at
FROM agent_task_queue AS child
JOIN agent_task_queue AS parent ON parent.id = child.parent_task_id
JOIN agent AS target ON target.id = child.agent_id
WHERE child.context->>'type' = 'subagent'
  AND parent.context->>'type' = 'agent_group_thread'
  AND parent.context->>'group_thread_id' IS NOT NULL
  AND child.context->>'source_agent_id' IS NOT NULL
  AND NOT EXISTS (
      SELECT 1
      FROM agent_group_message AS existing
      WHERE existing.provenance->>'source' = 'agent_session_spawn'
        AND existing.provenance->>'action' = 'spawn'
        AND existing.provenance->>'task_id' = child.id::text
  );
