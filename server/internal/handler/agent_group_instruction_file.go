package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

var allowedAgentGroupInstructionFiles = map[string]bool{
	"GROUP.md": true,
}

type AgentGroupInstructionFileResponse struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	GroupID     string          `json:"group_id"`
	FileName    string          `json:"file_name"`
	Content     string          `json:"content"`
	Metadata    json.RawMessage `json:"metadata"`
	CreatedBy   *string         `json:"created_by,omitempty"`
	UpdatedBy   *string         `json:"updated_by,omitempty"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

type AgentGroupInstructionFileRevisionResponse struct {
	ID                string          `json:"id"`
	InstructionFileID string          `json:"instruction_file_id"`
	WorkspaceID       string          `json:"workspace_id"`
	GroupID           string          `json:"group_id"`
	FileName          string          `json:"file_name"`
	Content           string          `json:"content"`
	Metadata          json.RawMessage `json:"metadata"`
	CreatedBy         *string         `json:"created_by,omitempty"`
	CreatedAt         string          `json:"created_at"`
}

type UpsertAgentGroupInstructionFileRequest struct {
	Content  string          `json:"content"`
	Metadata json.RawMessage `json:"metadata"`
}

func agentGroupInstructionFileToResponse(row db.AgentGroupInstructionFile) AgentGroupInstructionFileResponse {
	metadata := json.RawMessage(row.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	return AgentGroupInstructionFileResponse{
		ID:          uuidToString(row.ID),
		WorkspaceID: uuidToString(row.WorkspaceID),
		GroupID:     uuidToString(row.GroupID),
		FileName:    row.FileName,
		Content:     row.Content,
		Metadata:    metadata,
		CreatedBy:   uuidToPtr(row.CreatedBy),
		UpdatedBy:   uuidToPtr(row.UpdatedBy),
		CreatedAt:   timestampToString(row.CreatedAt),
		UpdatedAt:   timestampToString(row.UpdatedAt),
	}
}

func agentGroupInstructionFileRevisionToResponse(row db.AgentGroupInstructionFileRevision) AgentGroupInstructionFileRevisionResponse {
	metadata := json.RawMessage(row.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	return AgentGroupInstructionFileRevisionResponse{
		ID:                uuidToString(row.ID),
		InstructionFileID: uuidToString(row.InstructionFileID),
		WorkspaceID:       uuidToString(row.WorkspaceID),
		GroupID:           uuidToString(row.GroupID),
		FileName:          row.FileName,
		Content:           row.Content,
		Metadata:          metadata,
		CreatedBy:         uuidToPtr(row.CreatedBy),
		CreatedAt:         timestampToString(row.CreatedAt),
	}
}

func validateAgentGroupInstructionFileName(w http.ResponseWriter, fileName string) bool {
	if !allowedAgentGroupInstructionFiles[fileName] {
		writeError(w, http.StatusBadRequest, "invalid group instruction file name")
		return false
	}
	return true
}

func (h *Handler) ListAgentGroupInstructionFiles(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	rows, err := h.Queries.ListAgentGroupInstructionFiles(r.Context(), db.ListAgentGroupInstructionFilesParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list group instruction files")
		return
	}
	resp := make([]AgentGroupInstructionFileResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupInstructionFileToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetAgentGroupInstructionFile(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentGroupInstructionFileName(w, fileName) {
		return
	}
	row, err := h.Queries.GetAgentGroupInstructionFile(r.Context(), db.GetAgentGroupInstructionFileParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
		FileName:    fileName,
	})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "group instruction file not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get group instruction file")
		return
	}
	writeJSON(w, http.StatusOK, agentGroupInstructionFileToResponse(row))
}

func (h *Handler) UpsertAgentGroupInstructionFile(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentGroupInstructionFileName(w, fileName) {
		return
	}
	var req UpsertAgentGroupInstructionFileRequest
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
	row, err := h.Queries.UpsertAgentGroupInstructionFile(r.Context(), db.UpsertAgentGroupInstructionFileParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
		FileName:    fileName,
		Content:     req.Content,
		Metadata:    []byte(metadata),
		CreatedBy:   userID,
		UpdatedBy:   userID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upsert group instruction file")
		return
	}
	if _, err := h.Queries.CreateAgentGroupInstructionFileRevision(r.Context(), db.CreateAgentGroupInstructionFileRevisionParams{
		InstructionFileID: row.ID,
		WorkspaceID:       row.WorkspaceID,
		GroupID:           row.GroupID,
		FileName:          row.FileName,
		Content:           row.Content,
		Metadata:          row.Metadata,
		CreatedBy:         userID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create group instruction file revision")
		return
	}
	writeJSON(w, http.StatusOK, agentGroupInstructionFileToResponse(row))
}

func (h *Handler) ListAgentGroupInstructionFileRevisions(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentGroupInstructionFileName(w, fileName) {
		return
	}
	rows, err := h.Queries.ListAgentGroupInstructionFileRevisions(r.Context(), db.ListAgentGroupInstructionFileRevisionsParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
		FileName:    fileName,
		Limit:       20,
		Offset:      0,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list group instruction file revisions")
		return
	}
	resp := make([]AgentGroupInstructionFileRevisionResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupInstructionFileRevisionToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) RestoreAgentGroupInstructionFileRevision(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	fileName := chi.URLParam(r, "fileName")
	if !validateAgentGroupInstructionFileName(w, fileName) {
		return
	}
	revisionID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "revisionId"), "revision id")
	if !ok {
		return
	}
	revision, err := h.Queries.GetAgentGroupInstructionFileRevision(r.Context(), db.GetAgentGroupInstructionFileRevisionParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
		FileName:    fileName,
		ID:          revisionID,
	})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "group instruction file revision not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get group instruction file revision")
		return
	}
	userID, ok := parseUUIDOrBadRequest(w, requestUserID(r), "user id")
	if !ok {
		return
	}
	row, err := h.Queries.UpsertAgentGroupInstructionFile(r.Context(), db.UpsertAgentGroupInstructionFileParams{
		WorkspaceID: group.WorkspaceID,
		GroupID:     group.ID,
		FileName:    fileName,
		Content:     revision.Content,
		Metadata:    revision.Metadata,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to restore group instruction file revision")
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
	if _, err := h.Queries.CreateAgentGroupInstructionFileRevision(r.Context(), db.CreateAgentGroupInstructionFileRevisionParams{
		InstructionFileID: row.ID,
		WorkspaceID:       row.WorkspaceID,
		GroupID:           row.GroupID,
		FileName:          row.FileName,
		Content:           row.Content,
		Metadata:          restoreMetadata,
		CreatedBy:         userID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create restore revision")
		return
	}
	writeJSON(w, http.StatusOK, agentGroupInstructionFileToResponse(row))
}
