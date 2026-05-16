package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/multica-ai/multica/server/internal/service"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

type AgentSessionResponse struct {
	ID                string          `json:"id"`
	WorkspaceID       string          `json:"workspace_id"`
	AgentID           string          `json:"agent_id"`
	ParentSessionID   *string         `json:"parent_session_id,omitempty"`
	SessionKey        string          `json:"session_key"`
	Kind              string          `json:"kind"`
	Status            string          `json:"status"`
	IssueID           *string         `json:"issue_id,omitempty"`
	ChatSessionID     *string         `json:"chat_session_id,omitempty"`
	TaskID            *string         `json:"task_id,omitempty"`
	RuntimeID         *string         `json:"runtime_id,omitempty"`
	ExternalSessionID *string         `json:"external_session_id,omitempty"`
	WorkDir           *string         `json:"work_dir,omitempty"`
	RoutingContext    json.RawMessage `json:"routing_context"`
	Metadata          json.RawMessage `json:"metadata"`
	LastActiveAt      *string         `json:"last_active_at,omitempty"`
	CreatedAt         string          `json:"created_at"`
	UpdatedAt         string          `json:"updated_at"`
}

type AgentSessionMessageResponse struct {
	ID              string          `json:"id"`
	WorkspaceID     string          `json:"workspace_id"`
	SourceSessionID *string         `json:"source_session_id,omitempty"`
	TargetSessionID string          `json:"target_session_id"`
	SourceAgentID   *string         `json:"source_agent_id,omitempty"`
	TargetAgentID   *string         `json:"target_agent_id,omitempty"`
	MessageType     string          `json:"message_type"`
	Content         string          `json:"content"`
	Payload         json.RawMessage `json:"payload"`
	Provenance      json.RawMessage `json:"provenance"`
	Status          string          `json:"status"`
	IdempotencyKey  *string         `json:"idempotency_key,omitempty"`
	CreatedAt       string          `json:"created_at"`
	DeliveredAt     *string         `json:"delivered_at,omitempty"`
}

type CreateAgentSessionRequest struct {
	AgentID           string          `json:"agent_id"`
	ParentSessionID   string          `json:"parent_session_id"`
	SessionKey        string          `json:"session_key"`
	Kind              string          `json:"kind"`
	Status            string          `json:"status"`
	IssueID           string          `json:"issue_id"`
	ChatSessionID     string          `json:"chat_session_id"`
	TaskID            string          `json:"task_id"`
	RuntimeID         string          `json:"runtime_id"`
	ExternalSessionID string          `json:"external_session_id"`
	WorkDir           string          `json:"work_dir"`
	RoutingContext    json.RawMessage `json:"routing_context"`
	Metadata          json.RawMessage `json:"metadata"`
	parentSessionUUID pgtype.UUID
	issueUUID         pgtype.UUID
	chatSessionUUID   pgtype.UUID
	taskUUID          pgtype.UUID
	runtimeUUID       pgtype.UUID
}

type SendAgentSessionMessageRequest struct {
	SourceSessionID string          `json:"source_session_id"`
	MessageType     string          `json:"message_type"`
	Content         string          `json:"content"`
	Payload         json.RawMessage `json:"payload"`
	Provenance      json.RawMessage `json:"provenance"`
	IdempotencyKey  string          `json:"idempotency_key"`
}

type SpawnAgentSessionRequest struct {
	TargetAgentID  string          `json:"target_agent_id"`
	Prompt         string          `json:"prompt"`
	Priority       int32           `json:"priority"`
	TimeoutSeconds int32           `json:"timeout_seconds"`
	Metadata       json.RawMessage `json:"metadata"`
}

type SpawnAgentSessionResponse struct {
	Task    AgentTaskResponse    `json:"task"`
	Session AgentSessionResponse `json:"session"`
}

func agentSessionToResponse(row db.AgentSession) AgentSessionResponse {
	routingContext := json.RawMessage(row.RoutingContext)
	if len(routingContext) == 0 {
		routingContext = json.RawMessage("{}")
	}
	metadata := json.RawMessage(row.Metadata)
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}
	return AgentSessionResponse{
		ID:                uuidToString(row.ID),
		WorkspaceID:       uuidToString(row.WorkspaceID),
		AgentID:           uuidToString(row.AgentID),
		ParentSessionID:   uuidToPtr(row.ParentSessionID),
		SessionKey:        row.SessionKey,
		Kind:              row.Kind,
		Status:            row.Status,
		IssueID:           uuidToPtr(row.IssueID),
		ChatSessionID:     uuidToPtr(row.ChatSessionID),
		TaskID:            uuidToPtr(row.TaskID),
		RuntimeID:         uuidToPtr(row.RuntimeID),
		ExternalSessionID: textToPtr(row.ExternalSessionID),
		WorkDir:           textToPtr(row.WorkDir),
		RoutingContext:    routingContext,
		Metadata:          metadata,
		LastActiveAt:      timestampToPtr(row.LastActiveAt),
		CreatedAt:         timestampToString(row.CreatedAt),
		UpdatedAt:         timestampToString(row.UpdatedAt),
	}
}

func agentSessionMessageToResponse(row db.AgentSessionMessage) AgentSessionMessageResponse {
	payload := json.RawMessage(row.Payload)
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}
	provenance := json.RawMessage(row.Provenance)
	if len(provenance) == 0 {
		provenance = json.RawMessage("{}")
	}
	return AgentSessionMessageResponse{
		ID:              uuidToString(row.ID),
		WorkspaceID:     uuidToString(row.WorkspaceID),
		SourceSessionID: uuidToPtr(row.SourceSessionID),
		TargetSessionID: uuidToString(row.TargetSessionID),
		SourceAgentID:   uuidToPtr(row.SourceAgentID),
		TargetAgentID:   uuidToPtr(row.TargetAgentID),
		MessageType:     row.MessageType,
		Content:         row.Content,
		Payload:         payload,
		Provenance:      provenance,
		Status:          row.Status,
		IdempotencyKey:  textToPtr(row.IdempotencyKey),
		CreatedAt:       timestampToString(row.CreatedAt),
		DeliveredAt:     timestampToPtr(row.DeliveredAt),
	}
}

func (h *Handler) CreateAgentSession(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	h.createAgentSessionInWorkspace(w, r, workspaceID, true)
}

func (h *Handler) ListAgentSessions(w http.ResponseWriter, r *http.Request) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}

	var agentUUID pgtype.UUID
	if raw := r.URL.Query().Get("agent_id"); raw != "" {
		agentUUID, ok = parseUUIDOrBadRequest(w, raw, "agent_id")
		if !ok {
			return
		}
		agent, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentUUID, WorkspaceID: wsUUID})
		if err != nil {
			writeError(w, http.StatusNotFound, "agent not found")
			return
		}
		member, _ := h.workspaceMember(w, r, workspaceID)
		if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
			writeError(w, http.StatusForbidden, "insufficient permissions")
			return
		}
	}

	limit := int32(50)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 200 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = int32(parsed)
	}
	offset := int32(0)
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "invalid offset")
			return
		}
		offset = int32(parsed)
	}

	rows, err := h.Queries.ListAgentSessions(r.Context(), db.ListAgentSessionsParams{
		WorkspaceID: wsUUID,
		AgentID:     agentUUID,
		Status:      strOrNullText(r.URL.Query().Get("status")),
		Kind:        strOrNullText(r.URL.Query().Get("kind")),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent sessions")
		return
	}
	resp := make([]AgentSessionResponse, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, agentSessionToResponse(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) createAgentSessionInWorkspace(w http.ResponseWriter, r *http.Request, workspaceID string, requireProfileRead bool) {
	var req CreateAgentSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AgentID == "" {
		writeError(w, http.StatusBadRequest, "agent_id is required")
		return
	}
	if req.Kind == "" {
		req.Kind = "main"
	}
	if req.Status == "" {
		req.Status = "active"
	}

	agentUUID, ok := parseUUIDOrBadRequest(w, req.AgentID, "agent_id")
	if !ok {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	agent, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentUUID, WorkspaceID: wsUUID})
	if err != nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	if requireProfileRead {
		member, _ := h.workspaceMember(w, r, workspaceID)
		if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
			writeError(w, http.StatusForbidden, "insufficient permissions")
			return
		}
	}

	sessionKey := req.SessionKey
	if sessionKey == "" {
		sessionKey = fmt.Sprintf("agent:%s:%s", req.AgentID, req.Kind)
	}
	routingContext, metadata, valid := normalizeJSONPair(w, req.RoutingContext, req.Metadata)
	if !valid {
		return
	}
	if req.parentSessionUUID, ok = nullableUUIDParam(w, req.ParentSessionID, "parent_session_id"); !ok {
		return
	}
	if req.issueUUID, ok = nullableUUIDParam(w, req.IssueID, "issue_id"); !ok {
		return
	}
	if req.chatSessionUUID, ok = nullableUUIDParam(w, req.ChatSessionID, "chat_session_id"); !ok {
		return
	}
	if req.taskUUID, ok = nullableUUIDParam(w, req.TaskID, "task_id"); !ok {
		return
	}
	if req.runtimeUUID, ok = nullableUUIDParam(w, req.RuntimeID, "runtime_id"); !ok {
		return
	}
	if !h.validateAgentSessionRefs(w, r, wsUUID, agentUUID, req) {
		return
	}

	row, err := h.Queries.CreateAgentSession(r.Context(), db.CreateAgentSessionParams{
		WorkspaceID:       wsUUID,
		AgentID:           agentUUID,
		SessionKey:        sessionKey,
		Kind:              req.Kind,
		ParentSessionID:   req.parentSessionUUID,
		Status:            strToText(req.Status),
		IssueID:           req.issueUUID,
		ChatSessionID:     req.chatSessionUUID,
		TaskID:            req.taskUUID,
		RuntimeID:         req.runtimeUUID,
		ExternalSessionID: strOrNullText(req.ExternalSessionID),
		WorkDir:           strOrNullText(req.WorkDir),
		RoutingContext:    []byte(routingContext),
		Metadata:          []byte(metadata),
	})
	if err != nil {
		if isUniqueViolation(err) {
			existing, getErr := h.Queries.GetAgentSessionByKey(r.Context(), db.GetAgentSessionByKeyParams{
				WorkspaceID: wsUUID,
				SessionKey:  sessionKey,
			})
			if getErr == nil {
				if !requireProfileRead {
					if updated, updateErr := h.Queries.UpdateAgentSession(r.Context(), db.UpdateAgentSessionParams{
						WorkspaceID:       wsUUID,
						ID:                existing.ID,
						Status:            strToText(req.Status),
						ExternalSessionID: strOrNullText(req.ExternalSessionID),
						WorkDir:           strOrNullText(req.WorkDir),
						RoutingContext:    []byte(routingContext),
						Metadata:          []byte(metadata),
					}); updateErr == nil {
						existing = updated
					}
				}
				writeJSON(w, http.StatusOK, agentSessionToResponse(existing))
				return
			}
			writeError(w, http.StatusConflict, "session_key already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create agent session")
		return
	}
	writeJSON(w, http.StatusCreated, agentSessionToResponse(row))
}

func (h *Handler) CreateDaemonAgentSession(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	if !h.requireDaemonWorkspaceAccess(w, r, workspaceID) {
		return
	}
	h.createAgentSessionInWorkspace(w, r, workspaceID, false)
}

func (h *Handler) GetAgentSession(w http.ResponseWriter, r *http.Request) {
	row, ok := h.loadAgentSessionForUser(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, agentSessionToResponse(row))
}

func (h *Handler) GetDaemonAgentSession(w http.ResponseWriter, r *http.Request) {
	row, ok := h.loadAgentSessionForDaemon(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, agentSessionToResponse(row))
}

func (h *Handler) ListAgentSessionMessages(w http.ResponseWriter, r *http.Request) {
	row, ok := h.loadAgentSessionForUser(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.writeAgentSessionMessages(w, r, row)
}

func (h *Handler) writeAgentSessionMessages(w http.ResponseWriter, r *http.Request, row db.AgentSession) {
	rows, err := h.Queries.ListAgentSessionMessages(r.Context(), db.ListAgentSessionMessagesParams{
		WorkspaceID:     row.WorkspaceID,
		SourceSessionID: row.ID,
		Limit:           200,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list agent session messages")
		return
	}
	resp := make([]AgentSessionMessageResponse, 0, len(rows))
	for _, msg := range rows {
		resp = append(resp, agentSessionMessageToResponse(msg))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) ListDaemonAgentSessionMessages(w http.ResponseWriter, r *http.Request) {
	row, ok := h.loadAgentSessionForDaemon(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.writeAgentSessionMessages(w, r, row)
}

func (h *Handler) SendAgentSessionMessage(w http.ResponseWriter, r *http.Request) {
	target, ok := h.loadAgentSessionForUser(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.sendAgentSessionMessage(w, r, target, true)
}

func (h *Handler) sendAgentSessionMessage(w http.ResponseWriter, r *http.Request, target db.AgentSession, useUserLoader bool) {
	var req SendAgentSessionMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.MessageType == "" {
		req.MessageType = "message"
	}
	payload, provenance, valid := normalizeJSONPair(w, req.Payload, req.Provenance)
	if !valid {
		return
	}

	var sourceSessionID pgtype.UUID
	var sourceAgentID pgtype.UUID
	var sourceSession db.AgentSession
	sourceSessionValid := false
	if req.SourceSessionID != "" {
		var source db.AgentSession
		var ok bool
		if useUserLoader {
			source, ok = h.loadAgentSessionForUser(w, r, req.SourceSessionID)
		} else {
			source, ok = h.loadAgentSessionForDaemon(w, r, req.SourceSessionID)
		}
		if !ok {
			return
		}
		if source.WorkspaceID != target.WorkspaceID {
			writeError(w, http.StatusNotFound, "source session not found")
			return
		}
		sourceSessionID = source.ID
		sourceAgentID = source.AgentID
		sourceSession = source
		sourceSessionValid = true
	}
	if callerAgentID := r.Header.Get("X-Agent-ID"); callerAgentID != "" && uuidToString(sourceAgentID) != callerAgentID {
		writeError(w, http.StatusForbidden, "source_session_id does not belong to caller agent")
		return
	}

	row, err := h.Queries.CreateAgentSessionMessage(r.Context(), db.CreateAgentSessionMessageParams{
		WorkspaceID:     target.WorkspaceID,
		TargetSessionID: target.ID,
		Content:         req.Content,
		SourceSessionID: sourceSessionID,
		SourceAgentID:   sourceAgentID,
		TargetAgentID:   target.AgentID,
		MessageType:     strToText(req.MessageType),
		Payload:         []byte(payload),
		Provenance:      []byte(provenance),
		IdempotencyKey:  strOrNullText(req.IdempotencyKey),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to send agent session message")
		return
	}
	if sourceSessionValid {
		h.mirrorAgentSessionMessageToGroupThread(r, sourceSession, target, row)
	}
	writeJSON(w, http.StatusCreated, agentSessionMessageToResponse(row))
}

func (h *Handler) mirrorAgentSessionMessageToGroupThread(r *http.Request, source db.AgentSession, target db.AgentSession, msg db.AgentSessionMessage) {
	threadID, fromSource := h.agentSessionGroupThreadID(r, source)
	if !threadID.Valid {
		threadID, fromSource = h.agentSessionGroupThreadID(r, target)
	}
	if !threadID.Valid {
		return
	}

	content := msg.Content
	if targetAgent, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: target.AgentID, WorkspaceID: target.WorkspaceID}); err == nil && strings.TrimSpace(targetAgent.Name) != "" {
		content = "@" + targetAgent.Name + " " + content
	} else if fromSource {
		content = "@" + uuidToString(target.AgentID) + " " + content
	}
	provenancePayload := map[string]any{
		"source":              "agent_session_message",
		"action":              "send",
		"session_message_id":  uuidToString(msg.ID),
		"source_session_id":   uuidToString(source.ID),
		"target_session_id":   uuidToString(target.ID),
		"source_message_type": msg.MessageType,
	}
	if source.TaskID.Valid {
		provenancePayload["source_task_id"] = uuidToString(source.TaskID)
	}
	if target.TaskID.Valid {
		provenancePayload["target_task_id"] = uuidToString(target.TaskID)
	}
	provenance, _ := json.Marshal(provenancePayload)
	if _, err := h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
		WorkspaceID:   target.WorkspaceID,
		ThreadID:      threadID,
		SourceType:    "agent",
		SourceAgentID: source.AgentID,
		MessageType:   msg.MessageType,
		Content:       content,
		Payload:       msg.Payload,
		Provenance:    provenance,
	}); err != nil {
		return
	}
}

func (h *Handler) agentSessionGroupThreadID(r *http.Request, session db.AgentSession) (pgtype.UUID, bool) {
	if session.TaskID.Valid {
		task, err := h.Queries.GetAgentTask(r.Context(), session.TaskID)
		if err == nil {
			var ctx service.AgentGroupThreadContext
			if json.Unmarshal(task.Context, &ctx) == nil && ctx.Type == service.AgentGroupThreadContextType && ctx.GroupThreadID != "" {
				return parseUUID(ctx.GroupThreadID), true
			}
		}
	}
	if session.ParentSessionID.Valid {
		parent, err := h.Queries.GetAgentSession(r.Context(), db.GetAgentSessionParams{WorkspaceID: session.WorkspaceID, ID: session.ParentSessionID})
		if err == nil && parent.ID != session.ID {
			threadID, _ := h.agentSessionGroupThreadID(r, parent)
			return threadID, false
		}
	}
	return pgtype.UUID{}, false
}

func (h *Handler) SendDaemonAgentSessionMessage(w http.ResponseWriter, r *http.Request) {
	target, ok := h.loadAgentSessionForDaemon(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.sendAgentSessionMessage(w, r, target, false)
}

func (h *Handler) SpawnAgentSession(w http.ResponseWriter, r *http.Request) {
	source, ok := h.loadAgentSessionForUser(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.spawnAgentSessionFromSource(w, r, source, false)
}

func (h *Handler) SpawnDaemonAgentSession(w http.ResponseWriter, r *http.Request) {
	source, ok := h.loadAgentSessionForDaemon(w, r, chi.URLParam(r, "sessionId"))
	if !ok {
		return
	}
	h.spawnAgentSessionFromSource(w, r, source, true)
}

func (h *Handler) spawnAgentSessionFromSource(w http.ResponseWriter, r *http.Request, source db.AgentSession, enforceCallerAgent bool) {
	if enforceCallerAgent {
		if callerAgentID := r.Header.Get("X-Agent-ID"); callerAgentID != "" && callerAgentID != uuidToString(source.AgentID) {
			writeError(w, http.StatusForbidden, "source session does not belong to caller agent")
			return
		}
	}
	var req SpawnAgentSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.TargetAgentID == "" {
		writeError(w, http.StatusBadRequest, "target_agent_id is required")
		return
	}
	if req.Prompt == "" {
		writeError(w, http.StatusBadRequest, "prompt is required")
		return
	}
	if req.Priority < 0 || req.Priority > 4 {
		writeError(w, http.StatusBadRequest, "priority must be between 0 and 4")
		return
	}
	if req.TimeoutSeconds < 0 {
		writeError(w, http.StatusBadRequest, "timeout_seconds must be greater than or equal to 0")
		return
	}
	metadata, _, valid := normalizeJSONPair(w, req.Metadata, nil)
	if !valid {
		return
	}

	targetAgentUUID, ok := parseUUIDOrBadRequest(w, req.TargetAgentID, "target_agent_id")
	if !ok {
		return
	}
	if targetAgentUUID == source.AgentID {
		writeError(w, http.StatusBadRequest, "target_agent_id must be different from source agent")
		return
	}
	depth := agentSessionDepth(source) + 1
	if depth > 3 {
		writeError(w, http.StatusBadRequest, "subagent spawn depth limit exceeded")
		return
	}

	task, err := h.TaskService.EnqueueSubagentTask(
		r.Context(),
		source.WorkspaceID,
		targetAgentUUID,
		source.AgentID,
		source.ID,
		source.TaskID,
		source.IssueID,
		req.Prompt,
		req.Priority,
		req.TimeoutSeconds,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	routingContext, err := json.Marshal(map[string]any{
		"type":              service.SubagentContextType,
		"source_agent_id":   uuidToString(source.AgentID),
		"source_session_id": uuidToString(source.ID),
		"parent_task_id":    uuidToString(source.TaskID),
		"depth":             depth,
		"timeout_seconds":   req.TimeoutSeconds,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to build routing context")
		return
	}
	sessionKey := fmt.Sprintf("agent:%s:task:%s", req.TargetAgentID, uuidToString(task.ID))
	session, err := h.Queries.CreateAgentSession(r.Context(), db.CreateAgentSessionParams{
		WorkspaceID:     source.WorkspaceID,
		AgentID:         targetAgentUUID,
		SessionKey:      sessionKey,
		Kind:            "subagent",
		ParentSessionID: source.ID,
		Status:          strToText("idle"),
		IssueID:         source.IssueID,
		TaskID:          task.ID,
		RuntimeID:       task.RuntimeID,
		RoutingContext:  routingContext,
		Metadata:        []byte(metadata),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create subagent session")
		return
	}
	if targetAgent, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: targetAgentUUID, WorkspaceID: source.WorkspaceID}); err == nil {
		h.mirrorSubagentSpawnToGroupThread(r, source, targetAgent, task, req.Prompt)
	}

	respTask := taskToResponse(task)
	respTask.WorkspaceID = uuidToString(source.WorkspaceID)
	respTask.SubagentPrompt = req.Prompt
	respTask.SourceAgentID = uuidToString(source.AgentID)
	respTask.SourceSessionID = uuidToString(source.ID)
	writeJSON(w, http.StatusAccepted, SpawnAgentSessionResponse{
		Task:    respTask,
		Session: agentSessionToResponse(session),
	})
}

func (h *Handler) mirrorSubagentSpawnToGroupThread(r *http.Request, source db.AgentSession, targetAgent db.Agent, task db.AgentTaskQueue, prompt string) {
	threadID, _ := h.agentSessionGroupThreadID(r, source)
	if !threadID.Valid {
		return
	}
	targetName := strings.TrimSpace(targetAgent.Name)
	if targetName == "" {
		targetName = uuidToString(targetAgent.ID)
	}
	content := "@" + targetName + " 已委派：" + compactGroupThreadMessage(prompt, 240)
	payload, _ := json.Marshal(map[string]any{
		"target_agent_id":   uuidToString(targetAgent.ID),
		"target_agent_name": targetName,
		"task_id":           uuidToString(task.ID),
		"prompt":            prompt,
	})
	provenance, _ := json.Marshal(map[string]any{
		"source":          "agent_session_spawn",
		"action":          "spawn",
		"task_id":         uuidToString(task.ID),
		"parent_task_id":  uuidToString(source.TaskID),
		"source_session":  uuidToString(source.ID),
		"target_agent_id": uuidToString(targetAgent.ID),
	})
	_, _ = h.Queries.CreateAgentGroupMessage(r.Context(), db.CreateAgentGroupMessageParams{
		WorkspaceID:   source.WorkspaceID,
		ThreadID:      threadID,
		SourceType:    "agent",
		SourceAgentID: source.AgentID,
		MessageType:   "request",
		Content:       content,
		Payload:       payload,
		Provenance:    provenance,
	})
}

func compactGroupThreadMessage(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if s == "" || maxRunes <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "..."
}

func (h *Handler) ListQueuedDaemonAgentSessionMessages(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	if !h.requireDaemonWorkspaceAccess(w, r, workspaceID) {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	agentUUID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "agentId"), "agent id")
	if !ok {
		return
	}
	if callerAgentID := r.Header.Get("X-Agent-ID"); callerAgentID != "" && callerAgentID != uuidToString(agentUUID) {
		writeError(w, http.StatusForbidden, "agent id does not match caller")
		return
	}
	if _, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: agentUUID, WorkspaceID: wsUUID}); err != nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}

	limit := int32(50)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 200 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = int32(parsed)
	}

	rows, err := h.Queries.ListQueuedAgentSessionMessages(r.Context(), db.ListQueuedAgentSessionMessagesParams{
		WorkspaceID:   wsUUID,
		TargetAgentID: agentUUID,
		Limit:         limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list queued agent session messages")
		return
	}
	resp := make([]AgentSessionMessageResponse, 0, len(rows))
	for _, msg := range rows {
		resp = append(resp, agentSessionMessageToResponse(msg))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) MarkDaemonAgentSessionMessageDelivered(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	if !h.requireDaemonWorkspaceAccess(w, r, workspaceID) {
		return
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return
	}
	agentUUID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "agentId"), "agent id")
	if !ok {
		return
	}
	if callerAgentID := r.Header.Get("X-Agent-ID"); callerAgentID != "" && callerAgentID != uuidToString(agentUUID) {
		writeError(w, http.StatusForbidden, "agent id does not match caller")
		return
	}
	messageUUID, ok := parseUUIDOrBadRequest(w, chi.URLParam(r, "messageId"), "message id")
	if !ok {
		return
	}

	msg, err := h.Queries.GetAgentSessionMessage(r.Context(), db.GetAgentSessionMessageParams{WorkspaceID: wsUUID, ID: messageUUID})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "message not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get agent session message")
		return
	}
	if msg.TargetAgentID != agentUUID {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	if msg.Status != "queued" {
		writeJSON(w, http.StatusOK, agentSessionMessageToResponse(msg))
		return
	}

	row, err := h.Queries.MarkAgentSessionMessageDelivered(r.Context(), db.MarkAgentSessionMessageDeliveredParams{
		WorkspaceID: wsUUID,
		ID:          messageUUID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to mark agent session message delivered")
		return
	}
	writeJSON(w, http.StatusOK, agentSessionMessageToResponse(row))
}

func (h *Handler) loadAgentSessionForUser(w http.ResponseWriter, r *http.Request, sessionID string) (db.AgentSession, bool) {
	workspaceID := h.resolveWorkspaceID(r)
	if _, ok := h.workspaceMember(w, r, workspaceID); !ok {
		return db.AgentSession{}, false
	}
	sessionUUID, ok := parseUUIDOrBadRequest(w, sessionID, "session id")
	if !ok {
		return db.AgentSession{}, false
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return db.AgentSession{}, false
	}

	row, err := h.Queries.GetAgentSession(r.Context(), db.GetAgentSessionParams{WorkspaceID: wsUUID, ID: sessionUUID})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "agent session not found")
			return db.AgentSession{}, false
		}
		writeError(w, http.StatusInternalServerError, "failed to get agent session")
		return db.AgentSession{}, false
	}
	agent, err := h.Queries.GetAgentInWorkspace(r.Context(), db.GetAgentInWorkspaceParams{ID: row.AgentID, WorkspaceID: wsUUID})
	if err != nil {
		writeError(w, http.StatusNotFound, "agent session not found")
		return db.AgentSession{}, false
	}
	member, _ := h.workspaceMember(w, r, workspaceID)
	if !canReadAgentProfile(agent, requestUserID(r), member.Role) {
		writeError(w, http.StatusForbidden, "insufficient permissions")
		return db.AgentSession{}, false
	}
	return row, true
}

func (h *Handler) loadAgentSessionForDaemon(w http.ResponseWriter, r *http.Request, sessionID string) (db.AgentSession, bool) {
	workspaceID := chi.URLParam(r, "workspaceId")
	if !h.requireDaemonWorkspaceAccess(w, r, workspaceID) {
		return db.AgentSession{}, false
	}
	sessionUUID, ok := parseUUIDOrBadRequest(w, sessionID, "session id")
	if !ok {
		return db.AgentSession{}, false
	}
	wsUUID, ok := parseUUIDOrBadRequest(w, workspaceID, "workspace id")
	if !ok {
		return db.AgentSession{}, false
	}
	row, err := h.Queries.GetAgentSession(r.Context(), db.GetAgentSessionParams{WorkspaceID: wsUUID, ID: sessionUUID})
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "agent session not found")
			return db.AgentSession{}, false
		}
		writeError(w, http.StatusInternalServerError, "failed to get agent session")
		return db.AgentSession{}, false
	}
	return row, true
}

func normalizeJSONPair(w http.ResponseWriter, first, second json.RawMessage) (json.RawMessage, json.RawMessage, bool) {
	if len(first) == 0 {
		first = json.RawMessage("{}")
	}
	if len(second) == 0 {
		second = json.RawMessage("{}")
	}
	if !json.Valid(first) {
		writeError(w, http.StatusBadRequest, "payload JSON is invalid")
		return nil, nil, false
	}
	if !json.Valid(second) {
		writeError(w, http.StatusBadRequest, "metadata JSON is invalid")
		return nil, nil, false
	}
	return first, second, true
}

func nullableUUIDParam(w http.ResponseWriter, value, field string) (pgtype.UUID, bool) {
	if value == "" {
		return pgtype.UUID{}, true
	}
	return parseUUIDOrBadRequest(w, value, field)
}

func (h *Handler) validateAgentSessionRefs(w http.ResponseWriter, r *http.Request, workspaceID, agentID pgtype.UUID, req CreateAgentSessionRequest) bool {
	if req.ParentSessionID != "" {
		if _, err := h.Queries.GetAgentSession(r.Context(), db.GetAgentSessionParams{WorkspaceID: workspaceID, ID: req.parentSessionUUID}); err != nil {
			writeError(w, http.StatusBadRequest, "invalid parent_session_id")
			return false
		}
	}
	if req.IssueID != "" {
		if _, err := h.Queries.GetIssueInWorkspace(r.Context(), db.GetIssueInWorkspaceParams{ID: req.issueUUID, WorkspaceID: workspaceID}); err != nil {
			writeError(w, http.StatusBadRequest, "invalid issue_id")
			return false
		}
	}
	if req.ChatSessionID != "" {
		session, err := h.Queries.GetChatSession(r.Context(), req.chatSessionUUID)
		if err != nil || session.WorkspaceID != workspaceID {
			writeError(w, http.StatusBadRequest, "invalid chat_session_id")
			return false
		}
	}
	if req.TaskID != "" {
		task, err := h.Queries.GetAgentTask(r.Context(), req.taskUUID)
		if err != nil || task.AgentID != agentID {
			writeError(w, http.StatusBadRequest, "invalid task_id")
			return false
		}
	}
	if req.RuntimeID != "" {
		if _, err := h.Queries.GetAgentRuntimeForWorkspace(r.Context(), db.GetAgentRuntimeForWorkspaceParams{ID: req.runtimeUUID, WorkspaceID: workspaceID}); err != nil {
			writeError(w, http.StatusBadRequest, "invalid runtime_id")
			return false
		}
	}
	return true
}

func agentSessionDepth(session db.AgentSession) int {
	var context map[string]any
	if len(session.RoutingContext) == 0 {
		return 0
	}
	if err := json.Unmarshal(session.RoutingContext, &context); err != nil {
		return 0
	}
	switch value := context["depth"].(type) {
	case float64:
		return int(value)
	case int:
		return value
	default:
		return 0
	}
}
