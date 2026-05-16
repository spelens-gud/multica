package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

type AgentWorkspaceResponse struct {
	ID                 string          `json:"id"`
	WorkspaceID        string          `json:"workspace_id"`
	AgentID            string          `json:"agent_id"`
	Status             string          `json:"status"`
	DesiredState       json.RawMessage `json:"desired_state"`
	MaterializedState  json.RawMessage `json:"materialized_state"`
	LastMaterializedAt *string         `json:"last_materialized_at,omitempty"`
	LastError          *string         `json:"last_error,omitempty"`
	CreatedAt          string          `json:"created_at"`
	UpdatedAt          string          `json:"updated_at"`
}

type ReportAgentWorkspaceMaterializationRequest struct {
	Status            string          `json:"status"`
	MaterializedState json.RawMessage `json:"materialized_state"`
	LastError         string          `json:"last_error"`
}

func agentWorkspaceToResponse(row db.AgentWorkspace) AgentWorkspaceResponse {
	desiredState := json.RawMessage(row.DesiredState)
	if len(desiredState) == 0 {
		desiredState = json.RawMessage("{}")
	}
	materializedState := json.RawMessage(row.MaterializedState)
	if len(materializedState) == 0 {
		materializedState = json.RawMessage("{}")
	}
	return AgentWorkspaceResponse{
		ID:                 uuidToString(row.ID),
		WorkspaceID:        uuidToString(row.WorkspaceID),
		AgentID:            uuidToString(row.AgentID),
		Status:             row.Status,
		DesiredState:       desiredState,
		MaterializedState:  materializedState,
		LastMaterializedAt: timestampToPtr(row.LastMaterializedAt),
		LastError:          textToPtr(row.LastError),
		CreatedAt:          timestampToString(row.CreatedAt),
		UpdatedAt:          timestampToString(row.UpdatedAt),
	}
}

func (h *Handler) GetAgentWorkspace(w http.ResponseWriter, r *http.Request) {
	agent, member, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}

	row, err := h.Queries.GetAgentWorkspace(r.Context(), db.GetAgentWorkspaceParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
	})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "agent workspace not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get agent workspace")
		return
	}
	writeJSON(w, http.StatusOK, agentWorkspaceToResponse(row))
}

func (h *Handler) ReportAgentWorkspaceMaterialization(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	if !h.requireDaemonWorkspaceAccess(w, r, workspaceID) {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	agentID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "agentId"), "agent id")
	if !ok {
		return
	}
	if _, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentID, WorkspaceID: wsUUID}); err != nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}

	var req ReportAgentWorkspaceMaterializationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status == "" {
		writeError(w, http.StatusBadRequest, "status is required")
		return
	}
	if req.Status != "materialized" && req.Status != "stale" && req.Status != "error" && req.Status != "pending" {
		writeError(w, http.StatusBadRequest, "invalid status")
		return
	}
	materializedState := req.MaterializedState
	if len(materializedState) == 0 {
		materializedState = json.RawMessage("{}")
	}
	if !json.Valid(materializedState) {
		writeError(w, http.StatusBadRequest, "materialized_state must be valid JSON")
		return
	}

	row, err := h.Queries.ReportAgentWorkspaceMaterialization(r.Context(), db.ReportAgentWorkspaceMaterializationParams{
		WorkspaceID:       wsUUID,
		AgentID:           agentID,
		Status:            req.Status,
		MaterializedState: []byte(materializedState),
		LastError:         strOrNullText(req.LastError),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to report agent workspace materialization")
		return
	}
	writeJSON(w, http.StatusOK, agentWorkspaceToResponse(row))
}
