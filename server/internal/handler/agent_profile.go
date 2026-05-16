package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

var allowedAgentProfileFiles = map[string]bool{
	"AGENTS.md":    true,
	"SOUL.md":      true,
	"TOOLS.md":     true,
	"USER.md":      true,
	"IDENTITY.md":  true,
	"HEARTBEAT.md": true,
}

type AgentProfileFileResponse struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	AgentID     string          `json:"agent_id"`
	FileName    string          `json:"file_name"`
	Content     string          `json:"content"`
	Metadata    json.RawMessage `json:"metadata"`
	CreatedBy   *string         `json:"created_by,omitempty"`
	UpdatedBy   *string         `json:"updated_by,omitempty"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

type AgentProfileFileRevisionResponse struct {
	ID            string          `json:"id"`
	ProfileFileID string          `json:"profile_file_id"`
	WorkspaceID   string          `json:"workspace_id"`
	AgentID       string          `json:"agent_id"`
	FileName      string          `json:"file_name"`
	Content       string          `json:"content"`
	Metadata      json.RawMessage `json:"metadata"`
	CreatedBy     *string         `json:"created_by,omitempty"`
	CreatedAt     string          `json:"created_at"`
}

type UpsertAgentProfileFileRequest struct {
	Content  string          `json:"content"`
	Metadata json.RawMessage `json:"metadata"`
}

func agentProfileFileToResponse(row db.AgentProfileFile) AgentProfileFileResponse {
	metadata := json.RawMessage(row.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	return AgentProfileFileResponse{
		ID:          uuidToString(row.ID),
		WorkspaceID: uuidToString(row.WorkspaceID),
		AgentID:     uuidToString(row.AgentID),
		FileName:    row.FileName,
		Content:     row.Content,
		Metadata:    metadata,
		CreatedBy:   uuidToPtr(row.CreatedBy),
		UpdatedBy:   uuidToPtr(row.UpdatedBy),
		CreatedAt:   timestampToString(row.CreatedAt),
		UpdatedAt:   timestampToString(row.UpdatedAt),
	}
}

func agentProfileFileRevisionToResponse(row db.AgentProfileFileRevision) AgentProfileFileRevisionResponse {
	metadata := json.RawMessage(row.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	return AgentProfileFileRevisionResponse{
		ID:            uuidToString(row.ID),
		ProfileFileID: uuidToString(row.ProfileFileID),
		WorkspaceID:   uuidToString(row.WorkspaceID),
		AgentID:       uuidToString(row.AgentID),
		FileName:      row.FileName,
		Content:       row.Content,
		Metadata:      metadata,
		CreatedBy:     uuidToPtr(row.CreatedBy),
		CreatedAt:     timestampToString(row.CreatedAt),
	}
}

func (h *Handler) agentFromProfileRequest(w http.ResponseWriter, r *http.Request) (db.Agent, db.Member, bool) {
	agentID := chi.URLParam(r, "agentId")
	if agentID == "" {
		agentID = chi.URLParam(r, "id")
	}
	agent, ok := h.loadAgentForUser(w, r, agentID)
	if !ok {
		return db.Agent{}, db.Member{}, false
	}
	member, ok := h.workspaceMember(w, r, uuidToString(agent.WorkspaceID))
	if !ok {
		return db.Agent{}, db.Member{}, false
	}
	return agent, member, true
}

func canReadAgentProfile(agent db.Agent, userID, memberRole string) bool {
	if agent.Visibility != "private" {
		return true
	}
	return canViewAgentEnv(agent, userID, memberRole)
}

func validateAgentProfileFileName(w http.ResponseWriter, fileName string) bool {
	if !allowedAgentProfileFiles[fileName] {
		writeError(w, http.StatusBadRequest, "invalid profile file name")
		return false
	}
	return true
}

func (h *Handler) ListAgentProfileFiles(w http.ResponseWriter, r *http.Request) {
	agent, member, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}

	rows, err := h.Queries.ListAgentProfileFiles(r.Context(), db.ListAgentProfileFilesParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent profile files")
		return
	}
	resp := make([]AgentProfileFileResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentProfileFileToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetAgentProfileFile(w http.ResponseWriter, r *http.Request) {
	agent, member, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentProfileFileName(w, fileName) {
		return
	}

	row, err := h.Queries.GetAgentProfileFile(r.Context(), db.GetAgentProfileFileParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
		FileName:    fileName,
	})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "profile file not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get agent profile file")
		return
	}
	writeJSON(w, http.StatusOK, agentProfileFileToResponse(row))
}

func (h *Handler) ListAgentProfileFileRevisions(w http.ResponseWriter, r *http.Request) {
	agent, member, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentProfileFileName(w, fileName) {
		return
	}

	rows, err := h.Queries.ListAgentProfileFileRevisions(r.Context(), db.ListAgentProfileFileRevisionsParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
		FileName:    fileName,
		Limit:       20,
		Offset:      0,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list profile file revisions")
		return
	}
	resp := make([]AgentProfileFileRevisionResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentProfileFileRevisionToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) RestoreAgentProfileFileRevision(w http.ResponseWriter, r *http.Request) {
	agent, _, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !h.canManageAgent(w, r, agent) {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentProfileFileName(w, fileName) {
		return
	}
	revisionID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "revisionId"), "revision id")
	if !ok {
		return
	}

	revision, err := h.Queries.GetAgentProfileFileRevision(r.Context(), db.GetAgentProfileFileRevisionParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
		FileName:    fileName,
		ID:          revisionID,
	})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "profile file revision not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get profile file revision")
		return
	}
	userID, ok := parseUUIDOrBadRequest(w, requestUserID(r), "user id")
	if !ok {
		return
	}
	row, err := h.Queries.UpsertAgentProfileFile(r.Context(), db.UpsertAgentProfileFileParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
		FileName:    fileName,
		Content:     revision.Content,
		Metadata:    revision.Metadata,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to restore profile file revision")
		return
	}
	metadata := json.RawMessage(revision.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	restoreMetadata, _ := json.Marshal(map[string]any{
		"source":               "revision_restore",
		"restored_revision_id": uuidToString(revision.ID),
		"revision_metadata":    json.RawMessage(metadata),
	})
	if _, err := h.Queries.CreateAgentProfileFileRevision(r.Context(), db.CreateAgentProfileFileRevisionParams{
		ProfileFileID: row.ID,
		WorkspaceID:   row.WorkspaceID,
		AgentID:       row.AgentID,
		FileName:      row.FileName,
		Content:       row.Content,
		Metadata:      restoreMetadata,
		CreatedBy:     userID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create restore revision")
		return
	}
	writeJSON(w, http.StatusOK, agentProfileFileToResponse(row))
}

func (h *Handler) UpsertAgentProfileFile(w http.ResponseWriter, r *http.Request) {
	agent, _, ok := h.agentFromProfileRequest(w, r)
	if !ok {
		return
	}
	if !h.canManageAgent(w, r, agent) {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentProfileFileName(w, fileName) {
		return
	}

	var req UpsertAgentProfileFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	metadata := req.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	if !json.Valid(metadata) {
		writeError(w, http.StatusBadRequest, "metadata must be valid JSON")
		return
	}

	userID, ok := parseUUIDOrBadRequest(w, requestUserID(r), "user id")
	if !ok {
		return
	}
	row, err := h.Queries.UpsertAgentProfileFile(r.Context(), db.UpsertAgentProfileFileParams{
		WorkspaceID: agent.WorkspaceID,
		AgentID:     agent.ID,
		FileName:    fileName,
		Content:     req.Content,
		Metadata:    []byte(metadata),
		CreatedBy:   userID,
		UpdatedBy:   userID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upsert agent profile file")
		return
	}
	if _, err := h.Queries.CreateAgentProfileFileRevision(r.Context(), db.CreateAgentProfileFileRevisionParams{
		ProfileFileID: row.ID,
		WorkspaceID:   row.WorkspaceID,
		AgentID:       row.AgentID,
		FileName:      row.FileName,
		Content:       row.Content,
		Metadata:      row.Metadata,
		CreatedBy:     userID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create profile file revision")
		return
	}
	writeJSON(w, http.StatusOK, agentProfileFileToResponse(row))
}

func (h *Handler) listAgentProfileFilesForClaim(ctx context.Context, workspaceID, agentID pgtype.UUID) []AgentProfileFileResponse {
	rows, err := h.Queries.ListAgentProfileFiles(ctx, db.ListAgentProfileFilesParams{
		WorkspaceID: workspaceID,
		AgentID:     agentID,
	})
	if err != nil {
		return nil
	}
	resp := make([]AgentProfileFileResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentProfileFileToResponse(row))
	}
	return resp
}
