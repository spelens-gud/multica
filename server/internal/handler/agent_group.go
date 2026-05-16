package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

type AgentGroupResponse struct {
	ID                 string          `json:"id"`
	WorkspaceID        string          `json:"workspace_id"`
	Name               string          `json:"name"`
	Description        string          `json:"description"`
	AvatarURL          *string         `json:"avatar_url,omitempty"`
	CoordinatorAgentID string          `json:"coordinator_agent_id"`
	CoordinationMode   string          `json:"coordination_mode"`
	DelegationPolicy   json.RawMessage `json:"delegation_policy"`
	MaxDepth           int32           `json:"max_depth"`
	MaxParallel        int32           `json:"max_parallel"`
	TimeoutSeconds     int32           `json:"timeout_seconds"`
	Status             string          `json:"status"`
	CreatedBy          *string         `json:"created_by,omitempty"`
	ArchivedAt         *string         `json:"archived_at,omitempty"`
	ArchivedBy         *string         `json:"archived_by,omitempty"`
	CreatedAt          string          `json:"created_at"`
	UpdatedAt          string          `json:"updated_at"`
}

type AgentGroupMemberResponse struct {
	ID           string          `json:"id"`
	WorkspaceID  string          `json:"workspace_id"`
	GroupID      string          `json:"group_id"`
	AgentID      string          `json:"agent_id"`
	Role         string          `json:"role"`
	Position     int32           `json:"position"`
	Instructions string          `json:"instructions"`
	Metadata     json.RawMessage `json:"metadata"`
	CreatedAt    string          `json:"created_at"`
	UpdatedAt    string          `json:"updated_at"`
}

type AgentGroupLinkResponse struct {
	ID            string          `json:"id"`
	WorkspaceID   string          `json:"workspace_id"`
	SourceGroupID string          `json:"source_group_id"`
	TargetGroupID string          `json:"target_group_id"`
	LinkType      string          `json:"link_type"`
	Status        string          `json:"status"`
	Metadata      json.RawMessage `json:"metadata"`
	CreatedAt     string          `json:"created_at"`
	UpdatedAt     string          `json:"updated_at"`
}

type AgentGroupThreadResponse struct {
	ID              string          `json:"id"`
	WorkspaceID     string          `json:"workspace_id"`
	GroupID         string          `json:"group_id"`
	IssueID         *string         `json:"issue_id,omitempty"`
	ParentSessionID *string         `json:"parent_session_id,omitempty"`
	Title           string          `json:"title"`
	Objective       string          `json:"objective"`
	Status          string          `json:"status"`
	Result          json.RawMessage `json:"result"`
	Metadata        json.RawMessage `json:"metadata"`
	CreatedByType   string          `json:"created_by_type"`
	CreatedByID     *string         `json:"created_by_id,omitempty"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
	CompletedAt     *string         `json:"completed_at,omitempty"`
}

type AgentGroupMessageResponse struct {
	ID            string          `json:"id"`
	WorkspaceID   string          `json:"workspace_id"`
	ThreadID      string          `json:"thread_id"`
	SourceType    string          `json:"source_type"`
	SourceAgentID *string         `json:"source_agent_id,omitempty"`
	SourceGroupID *string         `json:"source_group_id,omitempty"`
	MessageType   string          `json:"message_type"`
	Content       string          `json:"content"`
	Payload       json.RawMessage `json:"payload"`
	Provenance    json.RawMessage `json:"provenance"`
	CreatedAt     string          `json:"created_at"`
}

type AgentGroupStartResponse struct {
	Thread AgentGroupThreadResponse `json:"thread"`
	Task   AgentTaskResponse        `json:"task"`
}

type AgentDelegationResponse struct {
	ID                 string          `json:"id"`
	WorkspaceID        string          `json:"workspace_id"`
	SourceGroupID      *string         `json:"source_group_id,omitempty"`
	TargetGroupID      *string         `json:"target_group_id,omitempty"`
	SourceThreadID     *string         `json:"source_thread_id,omitempty"`
	TargetThreadID     *string         `json:"target_thread_id,omitempty"`
	SourceSessionID    *string         `json:"source_session_id,omitempty"`
	TargetSessionID    *string         `json:"target_session_id,omitempty"`
	RequesterAgentID   *string         `json:"requester_agent_id,omitempty"`
	CoordinatorAgentID *string         `json:"coordinator_agent_id,omitempty"`
	Status             string          `json:"status"`
	Prompt             string          `json:"prompt"`
	Result             json.RawMessage `json:"result"`
	Metadata           json.RawMessage `json:"metadata"`
	Depth              int32           `json:"depth"`
	TimeoutSeconds     int32           `json:"timeout_seconds"`
	CreatedAt          string          `json:"created_at"`
	UpdatedAt          string          `json:"updated_at"`
	CompletedAt        *string         `json:"completed_at,omitempty"`
}

type AgentGroupDelegateResponse struct {
	Delegation AgentDelegationResponse  `json:"delegation"`
	Thread     AgentGroupThreadResponse `json:"thread"`
	Task       AgentTaskResponse        `json:"task"`
}

type CreateAgentGroupRequest struct {
	Name               string          `json:"name"`
	Description        string          `json:"description"`
	AvatarURL          string          `json:"avatar_url"`
	CoordinatorAgentID string          `json:"coordinator_agent_id"`
	CoordinationMode   string          `json:"coordination_mode"`
	DelegationPolicy   json.RawMessage `json:"delegation_policy"`
	MaxDepth           int32           `json:"max_depth"`
	MaxParallel        int32           `json:"max_parallel"`
	TimeoutSeconds     int32           `json:"timeout_seconds"`
}

type UpdateAgentGroupRequest struct {
	Name               *string         `json:"name"`
	Description        *string         `json:"description"`
	AvatarURL          *string         `json:"avatar_url"`
	CoordinatorAgentID *string         `json:"coordinator_agent_id"`
	CoordinationMode   *string         `json:"coordination_mode"`
	DelegationPolicy   json.RawMessage `json:"delegation_policy"`
	MaxDepth           *int32          `json:"max_depth"`
	MaxParallel        *int32          `json:"max_parallel"`
	TimeoutSeconds     *int32          `json:"timeout_seconds"`
	Status             *string         `json:"status"`
}

type UpsertAgentGroupMemberRequest struct {
	AgentID      string          `json:"agent_id"`
	Role         string          `json:"role"`
	Position     int32           `json:"position"`
	Instructions string          `json:"instructions"`
	Metadata     json.RawMessage `json:"metadata"`
}

type UpsertAgentGroupLinkRequest struct {
	TargetGroupID string          `json:"target_group_id"`
	LinkType      string          `json:"link_type"`
	Status        string          `json:"status"`
	Metadata      json.RawMessage `json:"metadata"`
}

type CreateAgentGroupThreadRequest struct {
	GroupID         string          `json:"group_id"`
	IssueID         string          `json:"issue_id"`
	ParentSessionID string          `json:"parent_session_id"`
	Title           string          `json:"title"`
	Objective       string          `json:"objective"`
	Metadata        json.RawMessage `json:"metadata"`
	Start           bool            `json:"start"`
}

type CreateAgentGroupMessageRequest struct {
	SourceType    string          `json:"source_type"`
	SourceAgentID string          `json:"source_agent_id"`
	SourceGroupID string          `json:"source_group_id"`
	MessageType   string          `json:"message_type"`
	Content       string          `json:"content"`
	Payload       json.RawMessage `json:"payload"`
	Provenance    json.RawMessage `json:"provenance"`
}

type DelegateAgentGroupThreadRequest struct {
	TargetGroupID  string          `json:"target_group_id"`
	Prompt         string          `json:"prompt"`
	Title          string          `json:"title"`
	Depth          int32           `json:"depth"`
	TimeoutSeconds int32           `json:"timeout_seconds"`
	Metadata       json.RawMessage `json:"metadata"`
}

type CompleteAgentGroupThreadRequest struct {
	Status string          `json:"status"`
	Result json.RawMessage `json:"result"`
}

type CancelAgentDelegationRequest struct {
	Result json.RawMessage `json:"result"`
}

func rawObject(raw []byte) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage("{}")
	}
	return json.RawMessage(raw)
}

func agentGroupToResponse(row db.AgentGroup) AgentGroupResponse {
	return AgentGroupResponse{
		ID:                 uuidToString(row.ID),
		WorkspaceID:        uuidToString(row.WorkspaceID),
		Name:               row.Name,
		Description:        row.Description,
		AvatarURL:          textToPtr(row.AvatarUrl),
		CoordinatorAgentID: uuidToString(row.CoordinatorAgentID),
		CoordinationMode:   row.CoordinationMode,
		DelegationPolicy:   rawObject(row.DelegationPolicy),
		MaxDepth:           row.MaxDepth,
		MaxParallel:        row.MaxParallel,
		TimeoutSeconds:     row.TimeoutSeconds,
		Status:             row.Status,
		CreatedBy:          uuidToPtr(row.CreatedBy),
		ArchivedAt:         timestampToPtr(row.ArchivedAt),
		ArchivedBy:         uuidToPtr(row.ArchivedBy),
		CreatedAt:          timestampToString(row.CreatedAt),
		UpdatedAt:          timestampToString(row.UpdatedAt),
	}
}

func agentGroupMemberToResponse(row db.AgentGroupMember) AgentGroupMemberResponse {
	return AgentGroupMemberResponse{
		ID:           uuidToString(row.ID),
		WorkspaceID:  uuidToString(row.WorkspaceID),
		GroupID:      uuidToString(row.GroupID),
		AgentID:      uuidToString(row.AgentID),
		Role:         row.Role,
		Position:     row.Position,
		Instructions: row.Instructions,
		Metadata:     rawObject(row.Metadata),
		CreatedAt:    timestampToString(row.CreatedAt),
		UpdatedAt:    timestampToString(row.UpdatedAt),
	}
}

func agentGroupLinkToResponse(row db.AgentGroupLink) AgentGroupLinkResponse {
	return AgentGroupLinkResponse{
		ID:            uuidToString(row.ID),
		WorkspaceID:   uuidToString(row.WorkspaceID),
		SourceGroupID: uuidToString(row.SourceGroupID),
		TargetGroupID: uuidToString(row.TargetGroupID),
		LinkType:      row.LinkType,
		Status:        row.Status,
		Metadata:      rawObject(row.Metadata),
		CreatedAt:     timestampToString(row.CreatedAt),
		UpdatedAt:     timestampToString(row.UpdatedAt),
	}
}

func agentGroupThreadToResponse(row db.AgentGroupThread) AgentGroupThreadResponse {
	return AgentGroupThreadResponse{
		ID:              uuidToString(row.ID),
		WorkspaceID:     uuidToString(row.WorkspaceID),
		GroupID:         uuidToString(row.GroupID),
		IssueID:         uuidToPtr(row.IssueID),
		ParentSessionID: uuidToPtr(row.ParentSessionID),
		Title:           row.Title,
		Objective:       row.Objective,
		Status:          row.Status,
		Result:          rawObject(row.Result),
		Metadata:        rawObject(row.Metadata),
		CreatedByType:   row.CreatedByType,
		CreatedByID:     uuidToPtr(row.CreatedByID),
		CreatedAt:       timestampToString(row.CreatedAt),
		UpdatedAt:       timestampToString(row.UpdatedAt),
		CompletedAt:     timestampToPtr(row.CompletedAt),
	}
}

func agentGroupMessageToResponse(row db.AgentGroupMessage) AgentGroupMessageResponse {
	return AgentGroupMessageResponse{
		ID:            uuidToString(row.ID),
		WorkspaceID:   uuidToString(row.WorkspaceID),
		ThreadID:      uuidToString(row.ThreadID),
		SourceType:    row.SourceType,
		SourceAgentID: uuidToPtr(row.SourceAgentID),
		SourceGroupID: uuidToPtr(row.SourceGroupID),
		MessageType:   row.MessageType,
		Content:       row.Content,
		Payload:       rawObject(row.Payload),
		Provenance:    rawObject(row.Provenance),
		CreatedAt:     timestampToString(row.CreatedAt),
	}
}

func agentDelegationToResponse(row db.AgentDelegation) AgentDelegationResponse {
	return AgentDelegationResponse{
		ID:                 uuidToString(row.ID),
		WorkspaceID:        uuidToString(row.WorkspaceID),
		SourceGroupID:      uuidToPtr(row.SourceGroupID),
		TargetGroupID:      uuidToPtr(row.TargetGroupID),
		SourceThreadID:     uuidToPtr(row.SourceThreadID),
		TargetThreadID:     uuidToPtr(row.TargetThreadID),
		SourceSessionID:    uuidToPtr(row.SourceSessionID),
		TargetSessionID:    uuidToPtr(row.TargetSessionID),
		RequesterAgentID:   uuidToPtr(row.RequesterAgentID),
		CoordinatorAgentID: uuidToPtr(row.CoordinatorAgentID),
		Status:             row.Status,
		Prompt:             row.Prompt,
		Result:             rawObject(row.Result),
		Metadata:           rawObject(row.Metadata),
		Depth:              row.Depth,
		TimeoutSeconds:     row.TimeoutSeconds,
		CreatedAt:          timestampToString(row.CreatedAt),
		UpdatedAt:          timestampToString(row.UpdatedAt),
		CompletedAt:        timestampToPtr(row.CompletedAt),
	}
}

func (h *Handler) ListAgentGroups(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	rows, err := h.Queries.ListAgentGroups(r.Context(), db.ListAgentGroupsParams{
		WorkspaceID: wsUUID,
		Status:      strOrNullText(r.URL.Query().Get("status")),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent groups")
		return
	}
	resp := make([]AgentGroupResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) CreateAgentGroup(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	member, ok := h.workspaceMember(w, r, workspaceID)
	if !ok {
		return
	}
	if !roleAllowed(member.Role, "owner", "admin") {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	var req CreateAgentGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	coordinatorID, ok := parseUUIDOrBadRequest(w, req.CoordinatorAgentID, "coordinator_agent_id")
	if !ok {
		return
	}
	if _, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: coordinatorID, WorkspaceID: wsUUID}); err != nil {
		writeError(w, http.StatusBadRequest, "coordinator_agent_id does not refer to an agent of this workspace")
		return
	}
	policy := req.DelegationPolicy
	if len(policy) == 0 {
		policy = json.RawMessage("{}")
	}
	group, err := h.Queries.CreateAgentGroup(r.Context(), db.CreateAgentGroupParams{
		WorkspaceID:        wsUUID,
		Name:               req.Name,
		CoordinatorAgentID: coordinatorID,
		Description:        req.Description,
		AvatarUrl:          strToText(req.AvatarURL),
		CoordinationMode:   req.CoordinationMode,
		DelegationPolicy:   []byte(policy),
		MaxDepth:           pgtype.Int4{Int32: req.MaxDepth, Valid: req.MaxDepth > 0},
		MaxParallel:        pgtype.Int4{Int32: req.MaxParallel, Valid: req.MaxParallel > 0},
		TimeoutSeconds:     pgtype.Int4{Int32: req.TimeoutSeconds, Valid: req.TimeoutSeconds > 0},
		CreatedBy:          parseUUID(requestUserID(r)),
	})
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "agent group name already exists")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create agent group")
		return
	}
	_, _ = h.Queries.UpsertAgentGroupMember(r.Context(), db.UpsertAgentGroupMemberParams{
		WorkspaceID: wsUUID,
		GroupID:     group.ID,
		AgentID:     coordinatorID,
		Role:        "coordinator",
		Position:    pgtype.Int4{Int32: 0, Valid: true},
		Metadata:    []byte("{}"),
	})
	h.publish("agent_group:created", workspaceID, "member", requestUserID(r), map[string]any{"agent_group": agentGroupToResponse(group)})
	writeJSON(w, http.StatusCreated, agentGroupToResponse(group))
}

func (h *Handler) GetAgentGroup(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, agentGroupToResponse(group))
}

func (h *Handler) UpdateAgentGroup(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	member, ok := h.workspaceMember(w, r, workspaceID)
	if !ok {
		return
	}
	if !roleAllowed(member.Role, "owner", "admin") {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	var req UpdateAgentGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	params := db.UpdateAgentGroupParams{
		ID:          group.ID,
		WorkspaceID: group.WorkspaceID,
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "name cannot be empty")
			return
		}
		params.Name = strToText(name)
	}
	if req.Description != nil {
		params.Description = strToText(*req.Description)
	}
	if req.AvatarURL != nil {
		params.AvatarUrl = strToText(*req.AvatarURL)
	}
	if req.CoordinatorAgentID != nil {
		agentID, ok := parseUUIDOrBadRequest(w, *req.CoordinatorAgentID, "coordinator_agent_id")
		if !ok {
			return
		}
		if _, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentID, WorkspaceID: group.WorkspaceID}); err != nil {
			writeError(w, http.StatusBadRequest, "coordinator_agent_id does not refer to an agent of this workspace")
			return
		}
		params.CoordinatorAgentID = agentID
	}
	if req.CoordinationMode != nil {
		params.CoordinationMode = strToText(*req.CoordinationMode)
	}
	if len(req.DelegationPolicy) > 0 {
		params.DelegationPolicy = []byte(req.DelegationPolicy)
	}
	if req.MaxDepth != nil {
		params.MaxDepth = pgtype.Int4{Int32: *req.MaxDepth, Valid: true}
	}
	if req.MaxParallel != nil {
		params.MaxParallel = pgtype.Int4{Int32: *req.MaxParallel, Valid: true}
	}
	if req.TimeoutSeconds != nil {
		params.TimeoutSeconds = pgtype.Int4{Int32: *req.TimeoutSeconds, Valid: true}
	}
	if req.Status != nil {
		params.Status = strToText(*req.Status)
	}
	updated, err := h.Queries.UpdateAgentGroup(r.Context(), params)
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "agent group name already exists")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update agent group")
		return
	}
	h.publish("agent_group:updated", workspaceID, "member", requestUserID(r), map[string]any{"agent_group": agentGroupToResponse(updated)})
	writeJSON(w, http.StatusOK, agentGroupToResponse(updated))
}

func (h *Handler) ArchiveAgentGroup(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	member, ok := h.workspaceMember(w, r, workspaceID)
	if !ok {
		return
	}
	if !roleAllowed(member.Role, "owner", "admin") {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	archived, err := h.Queries.ArchiveAgentGroup(r.Context(), db.ArchiveAgentGroupParams{
		ID:          group.ID,
		WorkspaceID: group.WorkspaceID,
		ArchivedBy:  parseUUID(requestUserID(r)),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to archive agent group")
		return
	}
	h.publish("agent_group:updated", workspaceID, "member", requestUserID(r), map[string]any{"agent_group": agentGroupToResponse(archived)})
	writeJSON(w, http.StatusOK, agentGroupToResponse(archived))
}

func (h *Handler) ListAgentGroupMembers(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	rows, err := h.Queries.ListAgentGroupMembers(r.Context(), db.ListAgentGroupMembersParams{WorkspaceID: group.WorkspaceID, GroupID: group.ID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent group members")
		return
	}
	resp := make([]AgentGroupMemberResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupMemberToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) UpsertAgentGroupMember(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	var req UpsertAgentGroupMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	agentID, ok := parseUUIDOrBadRequest(w, req.AgentID, "agent_id")
	if !ok {
		return
	}
	if _, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentID, WorkspaceID: group.WorkspaceID}); err != nil {
		writeError(w, http.StatusBadRequest, "agent_id does not refer to an agent of this workspace")
		return
	}
	metadata := req.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	role := req.Role
	if role == "" {
		role = "member"
	}
	row, err := h.Queries.UpsertAgentGroupMember(r.Context(), db.UpsertAgentGroupMemberParams{
		WorkspaceID:  group.WorkspaceID,
		GroupID:      group.ID,
		AgentID:      agentID,
		Role:         role,
		Position:     pgtype.Int4{Int32: req.Position, Valid: true},
		Instructions: req.Instructions,
		Metadata:     []byte(metadata),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upsert agent group member")
		return
	}
	writeJSON(w, http.StatusOK, agentGroupMemberToResponse(row))
}

func (h *Handler) DeleteAgentGroupMember(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	agentID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "agentId"), "agent id")
	if !ok {
		return
	}
	if agentID == group.CoordinatorAgentID {
		writeError(w, http.StatusBadRequest, "cannot remove coordinator from group")
		return
	}
	if err := h.Queries.DeleteAgentGroupMember(r.Context(), db.DeleteAgentGroupMemberParams{WorkspaceID: group.WorkspaceID, GroupID: group.ID, AgentID: agentID}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete agent group member")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListAgentGroupLinks(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
	if !ok {
		return
	}
	rows, err := h.Queries.ListAgentGroupLinks(r.Context(), db.ListAgentGroupLinksParams{WorkspaceID: group.WorkspaceID, SourceGroupID: group.ID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent group links")
		return
	}
	resp := make([]AgentGroupLinkResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupLinkToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) UpsertAgentGroupLink(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	var req UpsertAgentGroupLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	targetID, ok := parseUUIDOrBadRequest(w, req.TargetGroupID, "target_group_id")
	if !ok {
		return
	}
	if targetID == group.ID {
		writeError(w, http.StatusBadRequest, "target_group_id must be different from source group")
		return
	}
	if _, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: targetID, WorkspaceID: group.WorkspaceID}); err != nil {
		writeError(w, http.StatusBadRequest, "target_group_id does not refer to an agent group of this workspace")
		return
	}
	metadata := req.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	linkType := req.LinkType
	if linkType == "" {
		linkType = "delegate"
	}
	status := req.Status
	if status == "" {
		status = "active"
	}
	row, err := h.Queries.UpsertAgentGroupLink(r.Context(), db.UpsertAgentGroupLinkParams{
		WorkspaceID:   group.WorkspaceID,
		SourceGroupID: group.ID,
		TargetGroupID: targetID,
		LinkType:      linkType,
		Status:        status,
		Metadata:      []byte(metadata),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upsert agent group link")
		return
	}
	writeJSON(w, http.StatusOK, agentGroupLinkToResponse(row))
}

func (h *Handler) DeleteAgentGroupLink(w http.ResponseWriter, r *http.Request) {
	group, ok := h.loadMutableAgentGroupForUser(w, r)
	if !ok {
		return
	}
	targetID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "targetGroupId"), "target group id")
	if !ok {
		return
	}
	if err := h.Queries.DeleteAgentGroupLink(r.Context(), db.DeleteAgentGroupLinkParams{WorkspaceID: group.WorkspaceID, SourceGroupID: group.ID, TargetGroupID: targetID}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete agent group link")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListAgentGroupThreads(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	var groupID pgtype.UUID
	if raw := r.URL.Query().Get("group_id"); raw != "" {
		groupID, ok = parseUUIDOrBadRequest(w, raw, "group_id")
		if !ok {
			return
		}
	}
	limit, offset := parseLimitOffset(r, 50, 200)
	rows, err := h.Queries.ListAgentGroupThreads(r.Context(), db.ListAgentGroupThreadsParams{WorkspaceID: wsUUID, GroupID: groupID, Offset: offset, Limit: limit})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent group threads")
		return
	}
	resp := make([]AgentGroupThreadResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupThreadToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) CreateAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	var req CreateAgentGroupThreadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	groupID, ok := parseUUIDOrBadRequest(w, req.GroupID, "group_id")
	if !ok {
		return
	}
	group, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: groupID, WorkspaceID: wsUUID})
	if err != nil {
		writeError(w, http.StatusNotFound, "agent group not found")
		return
	}
	metadata := req.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	params := db.CreateAgentGroupThreadParams{
		WorkspaceID:   wsUUID,
		GroupID:       groupID,
		Title:         req.Title,
		Objective:     req.Objective,
		Metadata:      []byte(metadata),
		CreatedByType: "member",
		CreatedByID:   parseUUID(requestUserID(r)),
	}
	if req.IssueID != "" {
		params.IssueID, ok = parseUUIDOrBadRequest(w, req.IssueID, "issue_id")
		if !ok {
			return
		}
	}
	if req.ParentSessionID != "" {
		params.ParentSessionID, ok = parseUUIDOrBadRequest(w, req.ParentSessionID, "parent_session_id")
		if !ok {
			return
		}
	}
	if req.Start {
		params.Status = "running"
	}
	thread, err := h.Queries.CreateAgentGroupThread(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create agent group thread")
		return
	}
	if !req.Start {
		_, _ = h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
			WorkspaceID:   wsUUID,
			ThreadID:      thread.ID,
			Content:       thread.Objective,
			SourceType:    "member",
			MessageType:   "request",
			SourceGroupID: group.ID,
			Payload:       []byte("{}"),
			Provenance:    []byte("{}"),
		})
		writeJSON(w, http.StatusCreated, agentGroupThreadToResponse(thread))
		return
	}
	task, err := h.TaskService.EnqueueAgentGroupThreadTask(r.Context(), group, thread, thread.Objective, 0, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to start agent group thread: "+err.Error())
		return
	}
	taskID := uuidToString(task.ID)
	if updated, err := h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
		ID:          thread.ID,
		WorkspaceID: thread.WorkspaceID,
		Metadata:    mergeJSONFields(thread.Metadata, map[string]string{"task_id": taskID}),
	}); err == nil {
		thread = updated
	}
	_, _ = h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
		WorkspaceID:   wsUUID,
		ThreadID:      thread.ID,
		Content:       thread.Objective,
		SourceType:    "member",
		MessageType:   "request",
		SourceGroupID: group.ID,
		Payload:       mergeJSONFields(nil, map[string]string{"task_id": taskID}),
		Provenance:    mergeJSONFields(nil, map[string]string{"source": "agent_group_task", "task_id": taskID}),
	})
	writeJSON(w, http.StatusCreated, AgentGroupStartResponse{Thread: agentGroupThreadToResponse(thread), Task: taskToResponse(task)})
}

func (h *Handler) GetAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, agentGroupThreadToResponse(thread))
}

func (h *Handler) DeleteAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	if _, err := h.TaskService.CancelTasksForAgentGroupThread(r.Context(), thread.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to cancel agent group thread tasks")
		return
	}
	if err := h.Queries.DeleteAgentGroupThread(r.Context(), db.DeleteAgentGroupThreadParams{
		ID:          thread.ID,
		WorkspaceID: thread.WorkspaceID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete agent group thread")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) StartAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	group, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: thread.GroupID, WorkspaceID: thread.WorkspaceID})
	if err != nil {
		writeError(w, http.StatusNotFound, "agent group not found")
		return
	}
	thread, err = h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
		ID:          thread.ID,
		WorkspaceID: thread.WorkspaceID,
		Status:      strToText("running"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update agent group thread")
		return
	}
	task, err := h.TaskService.EnqueueAgentGroupThreadTask(r.Context(), group, thread, thread.Objective, 0, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to start agent group thread: "+err.Error())
		return
	}
	taskID := uuidToString(task.ID)
	if updated, err := h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
		ID:          thread.ID,
		WorkspaceID: thread.WorkspaceID,
		Metadata:    mergeJSONFields(thread.Metadata, map[string]string{"task_id": taskID}),
	}); err == nil {
		thread = updated
	}
	writeJSON(w, http.StatusOK, AgentGroupStartResponse{Thread: agentGroupThreadToResponse(thread), Task: taskToResponse(task)})
}

func (h *Handler) CompleteAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	var req CompleteAgentGroupThreadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	status := req.Status
	if status == "" {
		status = "completed"
	}
	if status != "completed" && status != "failed" && status != "cancelled" {
		writeError(w, http.StatusBadRequest, "status must be completed, failed, or cancelled")
		return
	}
	result := req.Result
	if len(result) == 0 {
		result = json.RawMessage("{}")
	}
	updated, err := h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
		ID:          thread.ID,
		WorkspaceID: thread.WorkspaceID,
		Status:      strToText(status),
		Result:      []byte(result),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to complete agent group thread")
		return
	}
	if err := h.TaskService.PropagateAgentGroupThreadResult(r.Context(), updated, status, []byte(result)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to propagate agent group thread result")
		return
	}
	if status == "cancelled" || status == "failed" {
		if _, err := h.TaskService.CancelTasksForAgentGroupThread(r.Context(), thread.ID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to cancel agent group thread tasks")
			return
		}
	}
	writeJSON(w, http.StatusOK, agentGroupThreadToResponse(updated))
}

func (h *Handler) DelegateAgentGroupThread(w http.ResponseWriter, r *http.Request) {
	sourceThread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	var req DelegateAgentGroupThreadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.Prompt == "" {
		writeError(w, http.StatusBadRequest, "prompt is required")
		return
	}
	targetGroupID, ok := parseUUIDOrBadRequest(w, req.TargetGroupID, "target_group_id")
	if !ok {
		return
	}
	sourceGroup, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: sourceThread.GroupID, WorkspaceID: sourceThread.WorkspaceID})
	if err != nil {
		writeError(w, http.StatusNotFound, "source agent group not found")
		return
	}
	targetGroup, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: targetGroupID, WorkspaceID: sourceThread.WorkspaceID})
	if err != nil {
		writeError(w, http.StatusNotFound, "target agent group not found")
		return
	}
	if targetGroup.Status == "archived" {
		writeError(w, http.StatusBadRequest, "cannot delegate to archived agent group")
		return
	}
	if req.Depth < 0 {
		writeError(w, http.StatusBadRequest, "depth must be non-negative")
		return
	}
	if req.Depth >= sourceGroup.MaxDepth {
		writeError(w, http.StatusBadRequest, "delegation depth exceeds source group max_depth")
		return
	}
	links, err := h.Queries.ListAgentGroupLinks(r.Context(), db.ListAgentGroupLinksParams{WorkspaceID: sourceThread.WorkspaceID, SourceGroupID: sourceGroup.ID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read agent group links")
		return
	}
	allowed := false
	for _, link := range links {
		if link.TargetGroupID == targetGroup.ID && link.Status == "active" && (link.LinkType == "delegate" || link.LinkType == "both") {
			allowed = true
			break
		}
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "target group is not in delegation allowlist")
		return
	}
	active, _ := h.Queries.ListAgentDelegations(r.Context(), db.ListAgentDelegationsParams{
		WorkspaceID:    sourceThread.WorkspaceID,
		SourceThreadID: sourceThread.ID,
		Limit:          200,
	})
	activeCount := int32(0)
	for _, delegation := range active {
		if delegation.Status == "queued" || delegation.Status == "running" {
			activeCount++
		}
	}
	if activeCount >= sourceGroup.MaxParallel {
		writeError(w, http.StatusTooManyRequests, "source group max_parallel delegation limit reached")
		return
	}
	metadata := req.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Delegated from group thread " + uuidToString(sourceThread.ID)
	}
	targetThread, err := h.Queries.CreateAgentGroupThread(r.Context(), db.CreateAgentGroupThreadParams{
		WorkspaceID:     sourceThread.WorkspaceID,
		GroupID:         targetGroup.ID,
		IssueID:         sourceThread.IssueID,
		ParentSessionID: sourceThread.ParentSessionID,
		Title:           title,
		Objective:       req.Prompt,
		Status:          "running",
		Metadata:        []byte(metadata),
		CreatedByType:   "system",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create target group thread")
		return
	}
	timeout := req.TimeoutSeconds
	if timeout <= 0 {
		timeout = targetGroup.TimeoutSeconds
	}
	delegation, err := h.Queries.CreateAgentDelegation(r.Context(), db.CreateAgentDelegationParams{
		WorkspaceID:        sourceThread.WorkspaceID,
		SourceGroupID:      sourceGroup.ID,
		TargetGroupID:      targetGroup.ID,
		SourceThreadID:     sourceThread.ID,
		TargetThreadID:     targetThread.ID,
		CoordinatorAgentID: targetGroup.CoordinatorAgentID,
		Status:             "running",
		Prompt:             req.Prompt,
		Metadata:           []byte(metadata),
		Depth:              pgtype.Int4{Int32: req.Depth + 1, Valid: true},
		TimeoutSeconds:     pgtype.Int4{Int32: timeout, Valid: timeout > 0},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create agent delegation")
		return
	}
	task, err := h.TaskService.EnqueueAgentGroupThreadTask(r.Context(), targetGroup, targetThread, req.Prompt, 0, req.Depth+1, timeout)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to start delegated group thread: "+err.Error())
		return
	}
	taskID := uuidToString(task.ID)
	if updated, err := h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
		ID:          targetThread.ID,
		WorkspaceID: targetThread.WorkspaceID,
		Metadata:    mergeJSONFields(targetThread.Metadata, map[string]string{"task_id": taskID}),
	}); err == nil {
		targetThread = updated
	}
	sourcePayload := mergeJSONFields(metadata, map[string]string{
		"target_group_id":  uuidToString(targetGroup.ID),
		"target_thread_id": uuidToString(targetThread.ID),
		"target_task_id":   taskID,
	})
	targetPayload := mergeJSONFields(metadata, map[string]string{
		"source_group_id":  uuidToString(sourceGroup.ID),
		"source_thread_id": uuidToString(sourceThread.ID),
		"task_id":          taskID,
	})
	sourceProvenance := mergeJSONFields(nil, map[string]string{
		"source":           "agent_group_delegation",
		"action":           "delegate",
		"target_group_id":  uuidToString(targetGroup.ID),
		"target_thread_id": uuidToString(targetThread.ID),
		"target_task_id":   taskID,
	})
	targetProvenance := mergeJSONFields(nil, map[string]string{
		"source":           "agent_group_delegation",
		"action":           "delegate",
		"source_group_id":  uuidToString(sourceGroup.ID),
		"source_thread_id": uuidToString(sourceThread.ID),
		"task_id":          taskID,
	})
	_, _ = h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
		WorkspaceID:   sourceThread.WorkspaceID,
		ThreadID:      sourceThread.ID,
		SourceType:    "agent",
		SourceAgentID: sourceGroup.CoordinatorAgentID,
		SourceGroupID: sourceGroup.ID,
		MessageType:   "request",
		Content:       "@" + targetGroup.Name + " " + req.Prompt,
		Payload:       sourcePayload,
		Provenance:    sourceProvenance,
	})
	_, _ = h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
		WorkspaceID:   targetThread.WorkspaceID,
		ThreadID:      targetThread.ID,
		SourceType:    "agent",
		SourceAgentID: sourceGroup.CoordinatorAgentID,
		SourceGroupID: sourceGroup.ID,
		MessageType:   "request",
		Content:       "@" + targetGroup.Name + " " + req.Prompt,
		Payload:       targetPayload,
		Provenance:    targetProvenance,
	})
	writeJSON(w, http.StatusCreated, AgentGroupDelegateResponse{
		Delegation: agentDelegationToResponse(delegation),
		Thread:     agentGroupThreadToResponse(targetThread),
		Task:       taskToResponse(task),
	})
}

func (h *Handler) ListAgentGroupThreadDelegations(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	limit, offset := parseLimitOffset(r, 50, 200)
	rows, err := h.Queries.ListAgentDelegations(r.Context(), db.ListAgentDelegationsParams{
		WorkspaceID:    thread.WorkspaceID,
		SourceThreadID: thread.ID,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent delegations")
		return
	}
	resp := make([]AgentDelegationResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentDelegationToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) CancelAgentDelegation(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	delegationID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "delegationId"), "delegation id")
	if !ok {
		return
	}
	var req CancelAgentDelegationRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	result := req.Result
	if len(result) == 0 {
		result = json.RawMessage(`{"reason":"cancelled"}`)
	}
	delegation, err := h.Queries.GetAgentDelegation(r.Context(), db.GetAgentDelegationParams{
		ID:          delegationID,
		WorkspaceID: wsUUID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusNotFound, "agent delegation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load agent delegation")
		return
	}
	updated, err := h.Queries.UpdateAgentDelegation(r.Context(), db.UpdateAgentDelegationParams{
		ID:          delegation.ID,
		WorkspaceID: delegation.WorkspaceID,
		Status:      strToText("cancelled"),
		Result:      []byte(result),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to cancel agent delegation")
		return
	}
	if delegation.TargetThreadID.Valid {
		_, _ = h.Queries.UpdateAgentGroupThread(r.Context(), db.UpdateAgentGroupThreadParams{
			ID:          delegation.TargetThreadID,
			WorkspaceID: delegation.WorkspaceID,
			Status:      strToText("cancelled"),
			Result:      []byte(result),
		})
		if _, err := h.TaskService.CancelTasksForAgentGroupThread(r.Context(), delegation.TargetThreadID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to cancel agent group thread tasks")
			return
		}
	}
	if err := h.TaskService.AppendAgentDelegationResult(r.Context(), updated, "cancelled", []byte(result)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to propagate agent delegation cancellation")
		return
	}
	writeJSON(w, http.StatusOK, agentDelegationToResponse(updated))
}

func (h *Handler) ListAgentGroupMessages(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	limit, offset := parseLimitOffset(r, 100, 500)
	rows, err := h.Queries.ListAgentGroupMessages(r.Context(), db.ListAgentGroupMessagesParams{WorkspaceID: thread.WorkspaceID, ThreadID: thread.ID, Offset: offset, Limit: limit})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent group messages")
		return
	}
	resp := make([]AgentGroupMessageResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentGroupMessageToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) CreateAgentGroupMessage(w http.ResponseWriter, r *http.Request) {
	thread, ok := h.loadAgentGroupThreadForUser(w, r, chi.URLParam(r, "threadId"))
	if !ok {
		return
	}
	var req CreateAgentGroupMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeError(w, http.StatusBadRequest, "content is required")
		return
	}
	sourceType := req.SourceType
	if sourceType == "" {
		sourceType = "member"
	}
	messageType := req.MessageType
	if messageType == "" {
		messageType = "message"
	}
	payload := req.Payload
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}
	provenance := req.Provenance
	if len(provenance) == 0 {
		provenance = json.RawMessage("{}")
	}
	params := db.CreateAgentGroupMessageParams{
		WorkspaceID: thread.WorkspaceID,
		ThreadID:    thread.ID,
		Content:     req.Content,
		SourceType:  sourceType,
		MessageType: messageType,
		Payload:     []byte(payload),
		Provenance:  []byte(provenance),
	}
	if req.SourceAgentID != "" {
		params.SourceAgentID, ok = parseUUIDOrBadRequest(w, req.SourceAgentID, "source_agent_id")
		if !ok {
			return
		}
	} else if sourceType == "agent" {
		if callerAgentID := strings.TrimSpace(r.Header.Get("X-Agent-ID")); callerAgentID != "" {
			params.SourceAgentID, ok = parseUUIDOrBadRequest(w, callerAgentID, "X-Agent-ID")
			if !ok {
				return
			}
		}
	}
	if req.SourceGroupID != "" {
		params.SourceGroupID, ok = parseUUIDOrBadRequest(w, req.SourceGroupID, "source_group_id")
		if !ok {
			return
		}
	}
	row, err := h.Queries.CreateAgentGroupMessage(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create agent group message")
		return
	}
	writeJSON(w, http.StatusCreated, agentGroupMessageToResponse(row))
}

func (h *Handler) loadAgentGroupForUser(w http.ResponseWriter, r *http.Request, groupID string) (db.AgentGroup, bool) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return db.AgentGroup{}, false
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return db.AgentGroup{}, false
	}
	groupUUID, ok := parseUUIDOrBadRequest(w, groupID, "agent group id")
	if !ok {
		return db.AgentGroup{}, false
	}
	group, err := h.Queries.GetAgentGroupInWorkspace(r.Context(), db.GetAgentGroupInWorkspaceParams{ID: groupUUID, WorkspaceID: wsUUID})
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusNotFound, "agent group not found")
			return db.AgentGroup{}, false
		}
		writeError(w, http.StatusInternalServerError, "failed to load agent group")
		return db.AgentGroup{}, false
	}
	return group, true
}

func (h *Handler) loadMutableAgentGroupForUser(w http.ResponseWriter, r *http.Request) (db.AgentGroup, bool) {
	workspaceID := h.resolveWorkspaceID(r)
	member, ok := h.workspaceMember(w, r, workspaceID)
	if !ok {
		return db.AgentGroup{}, false
	}
	if !roleAllowed(member.Role, "owner", "admin") {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return db.AgentGroup{}, false
	}
	return h.loadAgentGroupForUser(w, r, chi.URLParam(r, "groupId"))
}

func (h *Handler) loadAgentGroupThreadForUser(w http.ResponseWriter, r *http.Request, threadID string) (db.AgentGroupThread, bool) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return db.AgentGroupThread{}, false
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return db.AgentGroupThread{}, false
	}
	threadUUID, ok := parseUUIDOrBadRequest(w, threadID, "agent group thread id")
	if !ok {
		return db.AgentGroupThread{}, false
	}
	thread, err := h.Queries.GetAgentGroupThread(r.Context(), db.GetAgentGroupThreadParams{ID: threadUUID, WorkspaceID: wsUUID})
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusNotFound, "agent group thread not found")
			return db.AgentGroupThread{}, false
		}
		writeError(w, http.StatusInternalServerError, "failed to load agent group thread")
		return db.AgentGroupThread{}, false
	}
	return thread, true
}

func parseLimitOffset(r *http.Request, defaultLimit, maxLimit int32) (int32, int32) {
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && int32(parsed) <= maxLimit {
			limit = int32(parsed)
		}
	}
	offset := int32(0)
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}
	return limit, offset
}

func mergeJSONFields(raw json.RawMessage, fields map[string]string) []byte {
	obj := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &obj)
	}
	if obj == nil {
		obj = map[string]any{}
	}
	for key, value := range fields {
		obj[key] = value
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return []byte("{}")
	}
	return out
}
