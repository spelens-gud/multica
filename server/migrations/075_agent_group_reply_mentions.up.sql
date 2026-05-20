UPDATE agent_group_message AS m
SET content = '@' || COALESCE(NULLIF(target_agent.name, ''), target_session.agent_id::text) || ' ' || m.content
FROM agent_session AS target_session
JOIN agent AS target_agent ON target_agent.id = target_session.agent_id
WHERE m.provenance->>'source' = 'agent_session_message'
  AND m.provenance->>'action' = 'send'
  AND m.provenance->>'target_session_id' = target_session.id::text
  AND m.content NOT LIKE '@%';
