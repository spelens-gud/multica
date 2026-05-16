package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func requireAgentProfileTables(t *testing.T) {
	t.Helper()
	var count int
	if err := testPool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM information_schema.tables
		WHERE table_schema = 'public'
			AND table_name IN ('agent_profile_file', 'agent_workspace')
	`).Scan(&count); err != nil {
		t.Fatalf("check agent profile tables: %v", err)
	}
	if count != 2 {
		t.Skip("agent profile tables are not migrated")
	}
}

func requireAgentProfileRevisionTable(t *testing.T) {
	t.Helper()
	var exists bool
	if err := testPool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = 'public'
				AND table_name = 'agent_profile_file_revision'
		)
	`).Scan(&exists); err != nil {
		t.Fatalf("check agent profile revision table: %v", err)
	}
	if !exists {
		t.Skip("agent profile revision table is not migrated")
	}
}

func TestAgentProfileFileCRUD(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentProfileTables(t)

	agentID := createHandlerTestAgent(t, "Profile File CRUD Agent", nil)

	upsertReq := newRequest(http.MethodPut, "/api/agents/"+agentID+"/profile-files/SOUL.md", UpsertAgentProfileFileRequest{
		Content:  "你是一个严谨的工程代理。",
		Metadata: json.RawMessage(`{"source":"test"}`),
	})
	upsertReq = withURLParams(upsertReq, "id", agentID, "fileName", "SOUL.md")
	w := httptest.NewRecorder()
	testHandler.UpsertAgentProfileFile(w, upsertReq)
	if w.Code != http.StatusOK {
		t.Fatalf("UpsertAgentProfileFile: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var created AgentProfileFileResponse
	if err := json.NewDecoder(w.Body).Decode(&created); err != nil {
		t.Fatalf("decode upsert response: %v", err)
	}
	if created.FileName != "SOUL.md" || created.Content != "你是一个严谨的工程代理。" {
		t.Fatalf("unexpected profile file response: %+v", created)
	}

	getReq := newRequest(http.MethodGet, "/api/agents/"+agentID+"/profile-files/SOUL.md", nil)
	getReq = withURLParams(getReq, "id", agentID, "fileName", "SOUL.md")
	w = httptest.NewRecorder()
	testHandler.GetAgentProfileFile(w, getReq)
	if w.Code != http.StatusOK {
		t.Fatalf("GetAgentProfileFile: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	listReq := newRequest(http.MethodGet, "/api/agents/"+agentID+"/profile-files", nil)
	listReq = withURLParam(listReq, "id", agentID)
	w = httptest.NewRecorder()
	testHandler.ListAgentProfileFiles(w, listReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListAgentProfileFiles: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var files []AgentProfileFileResponse
	if err := json.NewDecoder(w.Body).Decode(&files); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(files) != 1 || files[0].FileName != "SOUL.md" {
		t.Fatalf("unexpected profile file list: %+v", files)
	}

	requireAgentProfileRevisionTable(t)
	revisionReq := newRequest(http.MethodGet, "/api/agents/"+agentID+"/profile-files/SOUL.md/revisions", nil)
	revisionReq = withURLParams(revisionReq, "id", agentID, "fileName", "SOUL.md")
	w = httptest.NewRecorder()
	testHandler.ListAgentProfileFileRevisions(w, revisionReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListAgentProfileFileRevisions: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var revisions []AgentProfileFileRevisionResponse
	if err := json.NewDecoder(w.Body).Decode(&revisions); err != nil {
		t.Fatalf("decode revisions response: %v", err)
	}
	if len(revisions) != 1 || revisions[0].Content != "你是一个严谨的工程代理。" {
		t.Fatalf("unexpected profile file revisions: %+v", revisions)
	}

	restoreReq := newRequest(http.MethodPost, "/api/agents/"+agentID+"/profile-files/SOUL.md/revisions/"+revisions[0].ID+"/restore", nil)
	restoreReq = withURLParams(restoreReq, "id", agentID, "fileName", "SOUL.md", "revisionId", revisions[0].ID)
	w = httptest.NewRecorder()
	testHandler.RestoreAgentProfileFileRevision(w, restoreReq)
	if w.Code != http.StatusOK {
		t.Fatalf("RestoreAgentProfileFileRevision: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var restored AgentProfileFileResponse
	if err := json.NewDecoder(w.Body).Decode(&restored); err != nil {
		t.Fatalf("decode restore response: %v", err)
	}
	if restored.Content != revisions[0].Content {
		t.Fatalf("unexpected restored content: %+v", restored)
	}
}

func TestAgentWorkspaceMaterializationReport(t *testing.T) {
	if testHandler == nil {
		t.Skip("handler test fixture unavailable")
	}
	requireAgentProfileTables(t)

	agentID := createHandlerTestAgent(t, "Workspace Materialization Agent", nil)

	reportReq := newDaemonTokenRequest(http.MethodPost, "/api/daemon/workspaces/"+testWorkspaceID+"/agents/"+agentID+"/workspace/materialization-report", ReportAgentWorkspaceMaterializationRequest{
		Status:            "materialized",
		MaterializedState: json.RawMessage(`{"workspace_dir":"/tmp/multica-agent","written":2}`),
	}, testWorkspaceID, "agent-workspace-test-daemon")
	reportReq = withURLParams(reportReq, "workspaceId", testWorkspaceID, "agentId", agentID)
	w := httptest.NewRecorder()
	testHandler.ReportAgentWorkspaceMaterialization(w, reportReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ReportAgentWorkspaceMaterialization: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	getReq := newRequest(http.MethodGet, "/api/agents/"+agentID+"/workspace", nil)
	getReq = withURLParam(getReq, "id", agentID)
	w = httptest.NewRecorder()
	testHandler.GetAgentWorkspace(w, getReq)
	if w.Code != http.StatusOK {
		t.Fatalf("GetAgentWorkspace: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var workspace AgentWorkspaceResponse
	if err := json.NewDecoder(w.Body).Decode(&workspace); err != nil {
		t.Fatalf("decode workspace response: %v", err)
	}
	if workspace.AgentID != agentID || workspace.Status != "materialized" {
		t.Fatalf("unexpected agent workspace response: %+v", workspace)
	}
	if workspace.LastMaterializedAt == nil {
		t.Fatalf("expected last_materialized_at to be set: %+v", workspace)
	}
}
