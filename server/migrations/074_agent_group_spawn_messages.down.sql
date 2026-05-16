DELETE FROM agent_group_message
WHERE provenance->>'source' = 'agent_session_spawn'
  AND provenance->>'action' = 'spawn';
