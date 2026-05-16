UPDATE agent_group_message AS m
SET source_agent_id = g.coordinator_agent_id
FROM agent_group_thread AS t
JOIN agent_group AS g ON g.id = t.group_id
WHERE m.thread_id = t.id
  AND m.source_type = 'agent'
  AND m.source_agent_id IS NULL
  AND m.source_group_id IS NULL
  AND g.coordinator_agent_id IS NOT NULL;
