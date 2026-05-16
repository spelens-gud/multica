UPDATE agent_group_thread AS thread
SET metadata = COALESCE(thread.metadata, '{}'::jsonb) || jsonb_build_object('chat_session_id', task.chat_session_id::text),
    updated_at = now()
FROM agent_task_queue AS task
WHERE task.chat_session_id IS NOT NULL
  AND task.context->>'type' = 'agent_group_thread'
  AND task.context->>'group_thread_id' = thread.id::text
  AND COALESCE(thread.metadata->>'chat_session_id', '') = '';
