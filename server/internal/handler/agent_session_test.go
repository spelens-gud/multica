package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/multica-ai/multica/server/pkg/protocol"
)

func requireAgentSessionTables(t *testing.T) {
	t.Helper()
	var count int
	if err := testPool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM information_schema.tables
		WHERE table_schema = 'public'
			AND table_name IN ('agent_session', 'agent_session_message')
	`).Scan(&count); err != nil {
		t.Fatalf("check agent session tables: %v", err)
	}
	if count != 2 {
		t.Skip("agent session tables are not migrated")
	}
}

func TestAgentSessionMessageFlow(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentSessionTables(t)

	agentID := createHandlerTestAgent(t, "Session Message Flow Agent", nil)

	createReq := newRequest(http.MethodPost, "/api/agent-sessions", CreateAgentSessionRequest{
		AgentID:    agentID,
		SessionKey: "agent:" + agentID + ":test",
		Kind:       "main",
		Metadata:   json.RawMessage(`{"purpose":"test"}`),
	})
	w := httptest.NewRecorder()
	testHandler.CreateAgentSession(w, createReq)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateAgentSession: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var session AgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&session); err != nil {
		t.Fatalf("decode create session response: %v", err)
	}
	if session.AgentID != agentID || session.Kind != "main" {
		t.Fatalf("unexpected session response: %+v", session)
	}

	listSessionsReq := newRequest(http.MethodGet, "/api/agent-sessions?agent_id="+agentID, nil)
	w = httptest.NewRecorder()
	testHandler.ListAgentSessions(w, listSessionsReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListAgentSessions: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var sessions []AgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&sessions); err != nil {
		t.Fatalf("decode list sessions response: %v", err)
	}
	if len(sessions) == 0 || sessions[0].ID != session.ID {
		t.Fatalf("unexpected list sessions response: %+v", sessions)
	}

	sendReq := newRequest(http.MethodPost, "/api/agent-sessions/"+session.ID+"/messages", SendAgentSessionMessageRequest{
		MessageType: "request",
		Content:     "请分析这个问题。",
		Payload:     json.RawMessage(`{"topic":"a2a"}`),
		Provenance:  json.RawMessage(`{"source":"handler-test"}`),
	})
	sendReq = withURLParam(sendReq, "sessionId", session.ID)
	w = httptest.NewRecorder()
	testHandler.SendAgentSessionMessage(w, sendReq)
	if w.Code != http.StatusCreated {
		t.Fatalf("SendAgentSessionMessage: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	listReq := newRequest(http.MethodGet, "/api/agent-sessions/"+session.ID+"/messages", nil)
	listReq = withURLParam(listReq, "sessionId", session.ID)
	w = httptest.NewRecorder()
	testHandler.ListAgentSessionMessages(w, listReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListAgentSessionMessages: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var messages []AgentSessionMessageResponse
	if err := json.NewDecoder(w.Body).Decode(&messages); err != nil {
		t.Fatalf("decode list messages response: %v", err)
	}
	if len(messages) != 1 || messages[0].Content != "请分析这个问题。" || messages[0].TargetSessionID != session.ID {
		t.Fatalf("unexpected messages response: %+v", messages)
	}
}

func TestDaemonAgentSessionMessageFlow(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentSessionTables(t)

	sourceAgentID := createHandlerTestAgent(t, "Daemon Source Agent", nil)
	targetAgentID := createHandlerTestAgent(t, "Daemon Target Agent", nil)

	createSourceReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions", CreateAgentSessionRequest{
		AgentID:    sourceAgentID,
		SessionKey: "agent:" + sourceAgentID + ":daemon-source",
		Kind:       "a2a",
	}, testWorkspaceID, "session-daemon")
	createSourceReq = withURLParam(createSourceReq, "workspaceId", testWorkspaceID)
	w := httptest.NewRecorder()
	testHandler.CreateDaemonAgentSession(w, createSourceReq)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("CreateDaemonAgentSession source: got %d: %s", w.Code, w.Body.String())
	}
	var source AgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&source); err != nil {
		t.Fatalf("decode source session: %v", err)
	}

	createTargetReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions", CreateAgentSessionRequest{
		AgentID:    targetAgentID,
		SessionKey: "agent:" + targetAgentID + ":daemon-target",
		Kind:       "a2a",
	}, testWorkspaceID, "session-daemon")
	createTargetReq = withURLParam(createTargetReq, "workspaceId", testWorkspaceID)
	w = httptest.NewRecorder()
	testHandler.CreateDaemonAgentSession(w, createTargetReq)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("CreateDaemonAgentSession target: got %d: %s", w.Code, w.Body.String())
	}
	var target AgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&target); err != nil {
		t.Fatalf("decode target session: %v", err)
	}

	spawnReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+source.ID+"/spawn", SpawnAgentSessionRequest{
		TargetAgentID: targetAgentID,
		Prompt:        "请分析方案并回传结果。",
		Priority:      2,
		Metadata:      json.RawMessage(`{"source":"spawn-test"}`),
	}, testWorkspaceID, "session-daemon")
	spawnReq = withURLParams(spawnReq, "workspaceId", testWorkspaceID, "sessionId", source.ID)
	spawnReq.Header.Set("X-Agent-ID", sourceAgentID)
	w = httptest.NewRecorder()
	testHandler.SpawnDaemonAgentSession(w, spawnReq)
	if w.Code != http.StatusAccepted {
		t.Fatalf("SpawnDaemonAgentSession: expected 202, got %d: %s", w.Code, w.Body.String())
	}
	var spawned SpawnAgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&spawned); err != nil {
		t.Fatalf("decode spawned session: %v", err)
	}
	if spawned.Session.ParentSessionID == nil || *spawned.Session.ParentSessionID != source.ID || spawned.Session.Kind != "subagent" {
		t.Fatalf("unexpected spawned session: %+v", spawned.Session)
	}
	if spawned.Task.Kind != "subagent" || spawned.Task.SubagentPrompt == "" || spawned.Task.SourceSessionID != source.ID {
		t.Fatalf("unexpected spawned task: %+v", spawned.Task)
	}
	if _, err := testPool.Exec(context.Background(), `UPDATE agent_task_queue SET status = 'running', started_at = now() WHERE id = $1`, spawned.Task.ID); err != nil {
		t.Fatalf("mark spawned task running: %v", err)
	}
	result, _ := json.Marshal(protocol.TaskCompletedPayload{Output: "子代理完成结果"})
	if _, err := testHandler.TaskService.CompleteTask(context.Background(), parseUUID(spawned.Task.ID), result, "external-child-session", "/tmp/child-workdir"); err != nil {
		t.Fatalf("complete spawned subagent task: %v", err)
	}
	getSpawnedReq := newDaemonTokenRequest(http.MethodGet, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+spawned.Session.ID, nil, testWorkspaceID, "session-daemon")
	getSpawnedReq = withURLParams(getSpawnedReq, "workspaceId", testWorkspaceID, "sessionId", spawned.Session.ID)
	w = httptest.NewRecorder()
	testHandler.GetDaemonAgentSession(w, getSpawnedReq)
	if w.Code != http.StatusOK {
		t.Fatalf("GetDaemonAgentSession spawned: got %d: %s", w.Code, w.Body.String())
	}
	var completedSpawned AgentSessionResponse
	if err := json.NewDecoder(w.Body).Decode(&completedSpawned); err != nil {
		t.Fatalf("decode completed spawned session: %v", err)
	}
	if completedSpawned.Status != "completed" || completedSpawned.ExternalSessionID == nil || *completedSpawned.ExternalSessionID != "external-child-session" {
		t.Fatalf("spawned session was not completed: %+v", completedSpawned)
	}
	listParentReq := newDaemonTokenRequest(http.MethodGet, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+source.ID+"/messages", nil, testWorkspaceID, "session-daemon")
	listParentReq = withURLParams(listParentReq, "workspaceId", testWorkspaceID, "sessionId", source.ID)
	w = httptest.NewRecorder()
	testHandler.ListDaemonAgentSessionMessages(w, listParentReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListDaemonAgentSessionMessages parent: got %d: %s", w.Code, w.Body.String())
	}
	var parentMessages []AgentSessionMessageResponse
	if err := json.NewDecoder(w.Body).Decode(&parentMessages); err != nil {
		t.Fatalf("decode parent messages: %v", err)
	}
	if len(parentMessages) != 1 || parentMessages[0].MessageType != "result" || !strings.Contains(parentMessages[0].Content, "子代理完成结果") {
		t.Fatalf("expected parent result message, got %+v", parentMessages)
	}

	sendReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+target.ID+"/messages", SendAgentSessionMessageRequest{
		SourceSessionID: source.ID,
		MessageType:     "request",
		Content:         "请给出方案。",
		Payload:         json.RawMessage(`{"topic":"daemon-a2a"}`),
		Provenance:      json.RawMessage(`{"source":"daemon-test"}`),
	}, testWorkspaceID, "session-daemon")
	sendReq = withURLParams(sendReq, "workspaceId", testWorkspaceID, "sessionId", target.ID)
	sendReq.Header.Set("X-Agent-ID", sourceAgentID)
	w = httptest.NewRecorder()
	testHandler.SendDaemonAgentSessionMessage(w, sendReq)
	if w.Code != http.StatusCreated {
		t.Fatalf("SendDaemonAgentSessionMessage: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	listReq := newDaemonTokenRequest(http.MethodGet, "/api/daemon/workspaces/"+testWorkspaceID+"/agent-sessions/"+target.ID+"/messages", nil, testWorkspaceID, "session-daemon")
	listReq = withURLParams(listReq, "workspaceId", testWorkspaceID, "sessionId", target.ID)
	w = httptest.NewRecorder()
	testHandler.ListDaemonAgentSessionMessages(w, listReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListDaemonAgentSessionMessages: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var messages []AgentSessionMessageResponse
	if err := json.NewDecoder(w.Body).Decode(&messages); err != nil {
		t.Fatalf("decode daemon messages: %v", err)
	}
	if len(messages) != 1 || messages[0].SourceSessionID == nil || *messages[0].SourceSessionID != source.ID {
		t.Fatalf("unexpected daemon messages: %+v", messages)
	}

	inboxReq := newDaemonTokenRequest(http.MethodGet, "/api/daemon/workspaces/"+testWorkspaceID+"/agents/"+targetAgentID+"/session-messages/queued", nil, testWorkspaceID, "session-daemon")
	inboxReq = withURLParams(inboxReq, "workspaceId", testWorkspaceID, "agentId", targetAgentID)
	inboxReq.Header.Set("X-Agent-ID", targetAgentID)
	w = httptest.NewRecorder()
	testHandler.ListQueuedDaemonAgentSessionMessages(w, inboxReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListQueuedDaemonAgentSessionMessages: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var inbox []AgentSessionMessageResponse
	if err := json.NewDecoder(w.Body).Decode(&inbox); err != nil {
		t.Fatalf("decode inbox: %v", err)
	}
	if len(inbox) != 1 || inbox[0].Status != "queued" {
		t.Fatalf("unexpected inbox: %+v", inbox)
	}

	deliverReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agents/"+targetAgentID+"/session-messages/"+inbox[0].ID+"/delivered", nil, testWorkspaceID, "session-daemon")
	deliverReq = withURLParams(deliverReq, "workspaceId", testWorkspaceID, "agentId", targetAgentID, "messageId", inbox[0].ID)
	deliverReq.Header.Set("X-Agent-ID", targetAgentID)
	w = httptest.NewRecorder()
	testHandler.MarkDaemonAgentSessionMessageDelivered(w, deliverReq)
	if w.Code != http.StatusOK {
		t.Fatalf("MarkDaemonAgentSessionMessageDelivered: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var delivered AgentSessionMessageResponse
	if err := json.NewDecoder(w.Body).Decode(&delivered); err != nil {
		t.Fatalf("decode delivered: %v", err)
	}
	if delivered.Status != "delivered" || delivered.DeliveredAt == nil {
		t.Fatalf("unexpected delivered message: %+v", delivered)
	}
}
