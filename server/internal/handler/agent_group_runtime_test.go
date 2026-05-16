package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	db "github.com/multica-ai/multica/server/pkg/db/generated"
	"github.com/multica-ai/multica/server/pkg/protocol"
)

func requireAgentGroupRuntimeTables(t *testing.T) {
	t.Helper()
	var count int
	if err := testPool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM information_schema.tables
		WHERE table_schema = 'public'
			AND table_name IN ('agent_group', 'agent_group_member', 'agent_group_thread')
	`).Scan(&count); err != nil {
		t.Fatalf("check agent group runtime tables: %v", err)
	}
	if count != 3 {
		t.Skip("agent group runtime tables are not migrated")
	}
}

func createHandlerTestAgentGroup(t *testing.T, name, coordinatorAgentID string) string {
	t.Helper()

	var groupID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO agent_group (workspace_id, name, coordinator_agent_id, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, testWorkspaceID, name, coordinatorAgentID, testUserID).Scan(&groupID); err != nil {
		t.Fatalf("failed to create agent group: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM agent_group WHERE id = $1`, groupID)
	})
	return groupID
}

func addHandlerTestAgentGroupMember(t *testing.T, groupID, agentID, role, instructions string, position int) {
	t.Helper()
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO agent_group_member (workspace_id, group_id, agent_id, role, instructions, position)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (group_id, agent_id) DO UPDATE SET
			role = EXCLUDED.role,
			instructions = EXCLUDED.instructions,
			position = EXCLUDED.position
	`, testWorkspaceID, groupID, agentID, role, instructions, position); err != nil {
		t.Fatalf("failed to add agent group member: %v", err)
	}
}

func upsertHandlerTestAgentProfileFile(t *testing.T, agentID, fileName, content string) {
	t.Helper()
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO agent_profile_file (workspace_id, agent_id, file_name, content, metadata, created_by, updated_by)
		VALUES ($1, $2, $3, $4, '{}'::jsonb, $5, $5)
		ON CONFLICT (agent_id, file_name) DO UPDATE SET content = EXCLUDED.content
	`, testWorkspaceID, agentID, fileName, content, testUserID); err != nil {
		t.Fatalf("failed to upsert agent profile file %s: %v", fileName, err)
	}
}

func TestAgentGroupChatRoutesFrontendPromptToFrontendMember(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)

	backendAgentID := createHandlerTestAgent(t, "Agent A", nil)
	frontendAgentID := createHandlerTestAgent(t, "Agent B", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村路由测试-"+strings.ReplaceAll(frontendAgentID[:8], "-", ""), backendAgentID)
	addHandlerTestAgentGroupMember(t, groupID, backendAgentID, "coordinator", "", 0)
	addHandlerTestAgentGroupMember(t, groupID, frontendAgentID, "member", "", 1)
	upsertHandlerTestAgentProfileFile(t, backendAgentID, "IDENTITY.md", "我是后端工程 Agent，负责 Go、数据库、接口和服务端实现。")
	upsertHandlerTestAgentProfileFile(t, frontendAgentID, "IDENTITY.md", "我是前端工程 Agent，负责 React、Next.js、shadcn、桌面端、Web 前端 UI 和页面实现。")

	var chatSessionID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO chat_session (workspace_id, agent_id, creator_id, title, target_type, agent_group_id)
		VALUES ($1, $2, $3, '前端问题路由测试', 'agent_group', $4)
		RETURNING id
	`, testWorkspaceID, backendAgentID, testUserID, groupID).Scan(&chatSessionID); err != nil {
		t.Fatalf("failed to create chat session: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM chat_session WHERE id = $1`, chatSessionID)
	})
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO chat_message (chat_session_id, role, content)
		VALUES ($1, 'user', '看看发布系统前端怎么实现的，需要检查 React 页面和 shadcn 组件')
	`, chatSessionID); err != nil {
		t.Fatalf("failed to create chat message: %v", err)
	}

	session, err := testHandler.Queries.GetChatSession(context.Background(), parseUUID(chatSessionID))
	if err != nil {
		t.Fatalf("load chat session: %v", err)
	}
	task, err := testHandler.TaskService.EnqueueChatTask(context.Background(), session)
	if err != nil {
		t.Fatalf("enqueue group chat task: %v", err)
	}

	if got := uuidToString(task.AgentID); got != frontendAgentID {
		t.Fatalf("expected frontend member task agent %s, got %s", frontendAgentID, got)
	}
}

func TestAgentGroupRoutingTreatsHeartbeatAsHeartbeatOnlyContext(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)

	backendAgentID := createHandlerTestAgent(t, "Agent C", nil)
	heartbeatAgentID := createHandlerTestAgent(t, "Agent D", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村心跳权重测试-"+strings.ReplaceAll(heartbeatAgentID[:8], "-", ""), backendAgentID)
	addHandlerTestAgentGroupMember(t, groupID, backendAgentID, "coordinator", "", 0)
	addHandlerTestAgentGroupMember(t, groupID, heartbeatAgentID, "member", "", 1)
	upsertHandlerTestAgentProfileFile(t, backendAgentID, "IDENTITY.md", "我是前端工程 Agent，负责 React、Next.js、shadcn、桌面端、Web 前端 UI 和页面实现。")
	upsertHandlerTestAgentProfileFile(t, heartbeatAgentID, "HEARTBEAT.md", "定期检查 React、Next.js、shadcn、桌面端、Web 前端 UI 和页面实现。")

	var chatSessionID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO chat_session (workspace_id, agent_id, creator_id, title, target_type, agent_group_id)
		VALUES ($1, $2, $3, '心跳权重测试', 'agent_group', $4)
		RETURNING id
	`, testWorkspaceID, backendAgentID, testUserID, groupID).Scan(&chatSessionID); err != nil {
		t.Fatalf("failed to create chat session: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM chat_session WHERE id = $1`, chatSessionID)
	})
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO chat_message (chat_session_id, role, content)
		VALUES ($1, 'user', '看看发布系统前端怎么实现的，需要检查 React 页面和 shadcn 组件')
	`, chatSessionID); err != nil {
		t.Fatalf("failed to create chat message: %v", err)
	}

	session, err := testHandler.Queries.GetChatSession(context.Background(), parseUUID(chatSessionID))
	if err != nil {
		t.Fatalf("load chat session: %v", err)
	}
	task, err := testHandler.TaskService.EnqueueChatTask(context.Background(), session)
	if err != nil {
		t.Fatalf("enqueue group chat task: %v", err)
	}

	if got := uuidToString(task.AgentID); got != backendAgentID {
		t.Fatalf("expected identity-matched agent %s, got %s", backendAgentID, got)
	}
}

func TestCompleteGroupChatTaskMarksThreadCompleted(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)

	agentID := createHandlerTestAgent(t, "群组完成状态 Agent", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村完成状态测试-"+strings.ReplaceAll(agentID[:8], "-", ""), agentID)
	addHandlerTestAgentGroupMember(t, groupID, agentID, "coordinator", "负责协调群组任务。", 0)

	var chatSessionID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO chat_session (workspace_id, agent_id, creator_id, title, target_type, agent_group_id)
		VALUES ($1, $2, $3, '群组完成状态测试', 'agent_group', $4)
		RETURNING id
	`, testWorkspaceID, agentID, testUserID, groupID).Scan(&chatSessionID); err != nil {
		t.Fatalf("failed to create chat session: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM chat_session WHERE id = $1`, chatSessionID)
	})
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO chat_message (chat_session_id, role, content)
		VALUES ($1, 'user', '请调研这个群组任务')
	`, chatSessionID); err != nil {
		t.Fatalf("failed to create chat message: %v", err)
	}

	session, err := testHandler.Queries.GetChatSession(context.Background(), parseUUID(chatSessionID))
	if err != nil {
		t.Fatalf("load chat session: %v", err)
	}
	task, err := testHandler.TaskService.EnqueueChatTask(context.Background(), session)
	if err != nil {
		t.Fatalf("enqueue group chat task: %v", err)
	}
	if _, err := testPool.Exec(context.Background(), `UPDATE agent_task_queue SET status = 'running', started_at = now() WHERE id = $1`, task.ID); err != nil {
		t.Fatalf("mark task running: %v", err)
	}
	result, _ := json.Marshal(protocol.TaskCompletedPayload{Output: "群组任务完成"})
	if _, err := testHandler.TaskService.CompleteTask(context.Background(), task.ID, result, "group-runtime-session", "/tmp/group-runtime-workdir"); err != nil {
		t.Fatalf("complete group chat task: %v", err)
	}

	var status string
	if err := testPool.QueryRow(context.Background(), `
		SELECT t.status
		FROM agent_group_thread t
		JOIN agent_task_queue q ON q.context->>'group_thread_id' = t.id::text
		WHERE q.id = $1
	`, task.ID).Scan(&status); err != nil {
		t.Fatalf("load group thread status: %v", err)
	}
	if status != "completed" {
		t.Fatalf("expected group thread completed, got %q", status)
	}
}

func TestDeleteAgentGroupThreadRemovesConversation(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)

	agentID := createHandlerTestAgent(t, "群组话题删除 Agent", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村话题删除测试-"+strings.ReplaceAll(agentID[:8], "-", ""), agentID)
	addHandlerTestAgentGroupMember(t, groupID, agentID, "coordinator", "负责协调群组任务。", 0)

	var threadID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO agent_group_thread (workspace_id, group_id, title, objective, status, created_by_type, created_by_id)
		VALUES ($1, $2, '删除测试话题', '验证删除话题时清理消息', 'running', 'member', $3)
		RETURNING id
	`, testWorkspaceID, groupID, testUserID).Scan(&threadID); err != nil {
		t.Fatalf("failed to create group thread: %v", err)
	}
	if _, err := testPool.Exec(context.Background(), `
		INSERT INTO agent_group_message (workspace_id, thread_id, source_type, message_type, content)
		VALUES ($1, $2, 'member', 'request', '删除测试消息')
	`, testWorkspaceID, threadID); err != nil {
		t.Fatalf("failed to create group message: %v", err)
	}

	req := newRequest(http.MethodDelete, "/api/agent-group-threads/"+threadID, nil)
	req = withURLParam(req, "threadId", threadID)
	w := httptest.NewRecorder()
	testHandler.DeleteAgentGroupThread(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("DeleteAgentGroupThread: expected 204, got %d: %s", w.Code, w.Body.String())
	}

	var threadCount int
	if err := testPool.QueryRow(context.Background(), `SELECT count(*) FROM agent_group_thread WHERE id = $1`, threadID).Scan(&threadCount); err != nil {
		t.Fatalf("count group thread: %v", err)
	}
	if threadCount != 0 {
		t.Fatalf("expected group thread to be deleted, got count %d", threadCount)
	}
	var messageCount int
	if err := testPool.QueryRow(context.Background(), `SELECT count(*) FROM agent_group_message WHERE thread_id = $1`, threadID).Scan(&messageCount); err != nil {
		t.Fatalf("count group messages: %v", err)
	}
	if messageCount != 0 {
		t.Fatalf("expected group thread messages to cascade-delete, got count %d", messageCount)
	}
}

func TestCreateAgentGroupMessageDefaultsSourceAgentFromHeader(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)

	agentID := createHandlerTestAgent(t, "群组消息归因 Agent", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村消息归因测试-"+strings.ReplaceAll(agentID[:8], "-", ""), agentID)
	addHandlerTestAgentGroupMember(t, groupID, agentID, "coordinator", "负责协调群组任务。", 0)

	var threadID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO agent_group_thread (workspace_id, group_id, title, objective, status, created_by_type, created_by_id)
		VALUES ($1, $2, '消息归因测试话题', '验证 X-Agent-ID 自动归因', 'running', 'member', $3)
		RETURNING id
	`, testWorkspaceID, groupID, testUserID).Scan(&threadID); err != nil {
		t.Fatalf("failed to create group thread: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM agent_group_thread WHERE id = $1`, threadID)
	})

	req := newRequest(http.MethodPost, "/api/agent-group-threads/"+threadID+"/messages", strings.NewReader(`{"source_type":"agent","message_type":"message","content":"正在拆分任务"}`))
	req = withURLParam(req, "threadId", threadID)
	req.Header.Set("X-Agent-ID", agentID)
	w := httptest.NewRecorder()
	testHandler.CreateAgentGroupMessage(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateAgentGroupMessage: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var sourceAgentID string
	if err := testPool.QueryRow(context.Background(), `
		SELECT source_agent_id::text
		FROM agent_group_message
		WHERE thread_id = $1 AND content = '正在拆分任务'
	`, threadID).Scan(&sourceAgentID); err != nil {
		t.Fatalf("load group message source agent: %v", err)
	}
	if sourceAgentID != agentID {
		t.Fatalf("expected source_agent_id %s, got %s", agentID, sourceAgentID)
	}
}

func TestSpawnSubagentMirrorsHandoffToGroupThread(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentGroupRuntimeTables(t)
	requireAgentSessionTables(t)

	sourceAgentID := createHandlerTestAgent(t, "群组协调归因 Agent", nil)
	targetAgentID := createHandlerTestAgent(t, "群组前端成员 Agent", nil)
	groupID := createHandlerTestAgentGroup(t, "技术村委派消息测试-"+strings.ReplaceAll(sourceAgentID[:8], "-", ""), sourceAgentID)
	addHandlerTestAgentGroupMember(t, groupID, sourceAgentID, "coordinator", "负责协调群组任务。", 0)
	addHandlerTestAgentGroupMember(t, groupID, targetAgentID, "member", "负责前端任务。", 1)

	var threadID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO agent_group_thread (workspace_id, group_id, title, objective, status, created_by_type, created_by_id)
		VALUES ($1, $2, '委派消息测试话题', '验证 spawn 时写入群组话题', 'running', 'member', $3)
		RETURNING id
	`, testWorkspaceID, groupID, testUserID).Scan(&threadID); err != nil {
		t.Fatalf("failed to create group thread: %v", err)
	}
	t.Cleanup(func() {
		testPool.Exec(context.Background(), `DELETE FROM agent_group_thread WHERE id = $1`, threadID)
	})

	group, err := testHandler.Queries.GetAgentGroupInWorkspace(context.Background(), db.GetAgentGroupInWorkspaceParams{ID: parseUUID(groupID), WorkspaceID: parseUUID(testWorkspaceID)})
	if err != nil {
		t.Fatalf("load group: %v", err)
	}
	thread, err := testHandler.Queries.GetAgentGroupThread(context.Background(), db.GetAgentGroupThreadParams{ID: parseUUID(threadID), WorkspaceID: parseUUID(testWorkspaceID)})
	if err != nil {
		t.Fatalf("load thread: %v", err)
	}
	parentTask, err := testHandler.TaskService.EnqueueAgentGroupThreadTask(context.Background(), group, thread, "请协调前后端调研", 2, 0)
	if err != nil {
		t.Fatalf("enqueue group thread task: %v", err)
	}

	var sourceSessionID string
	if err := testPool.QueryRow(context.Background(), `
		INSERT INTO agent_session (workspace_id, agent_id, session_key, kind, status, task_id, runtime_id)
		VALUES ($1, $2, $3, 'group_thread', 'running', $4, $5)
		RETURNING id
	`, testWorkspaceID, sourceAgentID, "agent:"+sourceAgentID+":group-spawn-test", parentTask.ID, parentTask.RuntimeID).Scan(&sourceSessionID); err != nil {
		t.Fatalf("failed to create source session: %v", err)
	}

	spawnReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+sourceSessionID+"/spawn", SpawnAgentSessionRequest{
		TargetAgentID: targetAgentID,
		Prompt:        "请调研发布系统前端实现，并给出关键页面和 API 调用。",
		Priority:      2,
	}, testWorkspaceID, "group-spawn-daemon")
	spawnReq = withURLParams(spawnReq, "workspaceId", testWorkspaceID, "sessionId", sourceSessionID)
	spawnReq.Header.Set("X-Agent-ID", sourceAgentID)
	w := httptest.NewRecorder()
	testHandler.SpawnDaemonAgentSession(w, spawnReq)
	if w.Code != http.StatusAccepted {
		t.Fatalf("SpawnDaemonAgentSession: expected 202, got %d: %s", w.Code, w.Body.String())
	}
	var spawned SpawnAgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&spawned); err != nil {
		t.Fatalf("decode spawned session: %v", err)
	}

	var content, sourceAgent string
	if err := testPool.QueryRow(context.Background(), `
		SELECT content, source_agent_id::text
		FROM agent_group_message
		WHERE thread_id = $1
		  AND provenance->>'source' = 'agent_session_spawn'
		  AND provenance->>'action' = 'spawn'
	`, threadID).Scan(&content, &sourceAgent); err != nil {
		t.Fatalf("load mirrored spawn group message: %v", err)
	}
	if sourceAgent != sourceAgentID || !strings.Contains(content, "@群组前端成员 Agent") {
		t.Fatalf("unexpected mirrored message source=%s content=%q", sourceAgent, content)
	}

	replyReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+sourceSessionID+"/messages", SendAgentSessionMessageRequest{
		SourceSessionID: spawned.Session.ID,
		MessageType:     "result",
		Content:         "前端实现调研完成，返回给 coordinator 汇总。",
	}, testWorkspaceID, "group-spawn-daemon")
	replyReq = withURLParams(replyReq, "workspaceId", testWorkspaceID, "sessionId", sourceSessionID)
	replyReq.Header.Set("X-Agent-ID", targetAgentID)
	w = httptest.NewRecorder()
	testHandler.SendDaemonAgentSessionMessage(w, replyReq)
	if w.Code != http.StatusCreated {
		t.Fatalf("SendDaemonAgentSessionMessage reply: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var replyContent, replySourceAgent string
	if err := testPool.QueryRow(context.Background(), `
		SELECT content, source_agent_id::text
		FROM agent_group_message
		WHERE thread_id = $1
		  AND provenance->>'source' = 'agent_session_message'
		  AND provenance->>'action' = 'send'
		ORDER BY created_at DESC
		LIMIT 1
	`, threadID).Scan(&replyContent, &replySourceAgent); err != nil {
		t.Fatalf("load mirrored reply group message: %v", err)
	}
	if replySourceAgent != targetAgentID || !strings.HasPrefix(replyContent, "@群组协调归因 Agent ") {
		t.Fatalf("unexpected mirrored reply source=%s content=%q", replySourceAgent, replyContent)
	}
}
