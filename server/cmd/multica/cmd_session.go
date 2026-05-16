package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var sessionCmd = &cobra.Command{
	Use:   "session",
	Short: "Work with Multica agent sessions and A2A messages",
}

var sessionCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an agent session",
	RunE:  runSessionCreate,
}

var sessionHistoryCmd = &cobra.Command{
	Use:   "history <session-id>",
	Short: "Read an agent session message history",
	Args:  exactArgs(1),
	RunE:  runSessionHistory,
}

var sessionSendCmd = &cobra.Command{
	Use:   "send <target-session-id>",
	Short: "Send an A2A message to another agent session",
	Args:  exactArgs(1),
	RunE:  runSessionSend,
}

var sessionReportCmd = &cobra.Command{
	Use:   "report <target-session-id>",
	Short: "Send a structured result message to another agent session",
	Args:  exactArgs(1),
	RunE:  runSessionReport,
}

var sessionInboxCmd = &cobra.Command{
	Use:   "inbox",
	Short: "Read queued A2A messages for the current agent",
	RunE:  runSessionInbox,
}

var sessionSpawnCmd = &cobra.Command{
	Use:   "spawn <target-agent-id>",
	Short: "Spawn a delegated subagent task",
	Args:  exactArgs(1),
	RunE:  runSessionSpawn,
}

func init() {
	sessionCmd.AddCommand(sessionCreateCmd)
	sessionCmd.AddCommand(sessionHistoryCmd)
	sessionCmd.AddCommand(sessionSendCmd)
	sessionCmd.AddCommand(sessionReportCmd)
	sessionCmd.AddCommand(sessionInboxCmd)
	sessionCmd.AddCommand(sessionSpawnCmd)

	sessionCreateCmd.Flags().String("agent-id", "", "Agent ID (default: MULTICA_AGENT_ID)")
	sessionCreateCmd.Flags().String("session-key", "", "Stable session key")
	sessionCreateCmd.Flags().String("kind", "a2a", "Session kind: main, issue_task, chat, a2a, subagent, heartbeat")
	sessionCreateCmd.Flags().String("status", "active", "Session status")
	sessionCreateCmd.Flags().String("parent-session-id", "", "Parent session ID")
	sessionCreateCmd.Flags().String("issue-id", "", "Related issue ID")
	sessionCreateCmd.Flags().String("chat-session-id", "", "Related chat session ID")
	sessionCreateCmd.Flags().String("task-id", "", "Related task ID")
	sessionCreateCmd.Flags().String("runtime-id", "", "Related runtime ID")
	sessionCreateCmd.Flags().String("external-session-id", "", "Provider session ID")
	sessionCreateCmd.Flags().String("work-dir", "", "Local workdir")
	sessionCreateCmd.Flags().String("routing-context", "{}", "Routing context JSON object")
	sessionCreateCmd.Flags().String("metadata", "{}", "Metadata JSON object")
	sessionCreateCmd.Flags().String("output", "json", "Output format: table or json")

	sessionHistoryCmd.Flags().String("output", "json", "Output format: table or json")

	addSessionMessageFlags(sessionSendCmd, "message")
	addSessionMessageFlags(sessionReportCmd, "result")

	sessionInboxCmd.Flags().String("agent-id", "", "Agent ID (default: MULTICA_AGENT_ID)")
	sessionInboxCmd.Flags().Int("limit", 50, "Maximum number of queued messages to fetch")
	sessionInboxCmd.Flags().Bool("mark-delivered", true, "Mark fetched queued messages as delivered")
	sessionInboxCmd.Flags().String("output", "json", "Output format: table or json")

	sessionSpawnCmd.Flags().String("source-session-id", "", "Source session ID (default: MULTICA_AGENT_SESSION_ID)")
	sessionSpawnCmd.Flags().String("prompt", "", "Delegated task prompt")
	sessionSpawnCmd.Flags().Bool("prompt-stdin", false, "Read delegated task prompt from stdin")
	sessionSpawnCmd.Flags().Int("priority", 2, "Task priority: 0-4")
	sessionSpawnCmd.Flags().Int("timeout-seconds", 0, "Optional subagent task timeout in seconds")
	sessionSpawnCmd.Flags().String("metadata", "{}", "Metadata JSON object")
	sessionSpawnCmd.Flags().String("output", "json", "Output format: table or json")
}

func addSessionMessageFlags(cmd *cobra.Command, defaultType string) {
	cmd.Flags().String("source-session-id", "", "Source session ID (default: MULTICA_AGENT_SESSION_ID)")
	cmd.Flags().String("type", defaultType, "Message type: message, request, reply, result, system")
	cmd.Flags().String("content", "", "Message content")
	cmd.Flags().Bool("content-stdin", false, "Read message content from stdin")
	cmd.Flags().String("payload", "{}", "Payload JSON object")
	cmd.Flags().String("provenance", "{}", "Provenance JSON object")
	cmd.Flags().String("idempotency-key", "", "Idempotency key")
	cmd.Flags().String("output", "json", "Output format: table or json")
}

func runSessionCreate(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	if _, err := requireWorkspaceID(cmd); err != nil {
		return err
	}

	agentID, _ := cmd.Flags().GetString("agent-id")
	if agentID == "" {
		agentID = os.Getenv("MULTICA_AGENT_ID")
	}
	if agentID == "" {
		return fmt.Errorf("agent id is required: pass --agent-id or set MULTICA_AGENT_ID")
	}

	routingContext, err := jsonObjectFlag(cmd, "routing-context")
	if err != nil {
		return err
	}
	metadata, err := jsonObjectFlag(cmd, "metadata")
	if err != nil {
		return err
	}

	body := map[string]any{
		"agent_id":            agentID,
		"session_key":         mustFlagString(cmd, "session-key"),
		"kind":                mustFlagString(cmd, "kind"),
		"status":              mustFlagString(cmd, "status"),
		"parent_session_id":   mustFlagString(cmd, "parent-session-id"),
		"issue_id":            mustFlagString(cmd, "issue-id"),
		"chat_session_id":     mustFlagString(cmd, "chat-session-id"),
		"task_id":             mustFlagString(cmd, "task-id"),
		"runtime_id":          mustFlagString(cmd, "runtime-id"),
		"external_session_id": mustFlagString(cmd, "external-session-id"),
		"work_dir":            mustFlagString(cmd, "work-dir"),
		"routing_context":     routingContext,
		"metadata":            metadata,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var resp map[string]any
	if err := client.PostJSON(ctx, daemonSessionPath(client.WorkspaceID), body, &resp); err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return printSessionResult(cmd, resp)
}

func runSessionHistory(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	if _, err := requireWorkspaceID(cmd); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var messages []map[string]any
	path := daemonSessionPath(client.WorkspaceID) + "/" + url.PathEscape(args[0]) + "/messages"
	if err := client.GetJSON(ctx, path, &messages); err != nil {
		return fmt.Errorf("read session history: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, messages)
	}
	rows := make([][]string, 0, len(messages))
	for _, msg := range messages {
		rows = append(rows, []string{
			truncateID(strVal(msg, "id")),
			strVal(msg, "message_type"),
			truncateID(strVal(msg, "source_session_id")),
			truncateID(strVal(msg, "target_session_id")),
			strVal(msg, "status"),
			strVal(msg, "content"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "TYPE", "SOURCE", "TARGET", "STATUS", "CONTENT"}, rows)
	return nil
}

func runSessionSend(cmd *cobra.Command, args []string) error {
	return runSessionMessage(cmd, args[0])
}

func runSessionReport(cmd *cobra.Command, args []string) error {
	return runSessionMessage(cmd, args[0])
}

func runSessionSpawn(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	if _, err := requireWorkspaceID(cmd); err != nil {
		return err
	}

	sourceSessionID, _ := cmd.Flags().GetString("source-session-id")
	if sourceSessionID == "" {
		sourceSessionID = os.Getenv("MULTICA_AGENT_SESSION_ID")
	}
	if sourceSessionID == "" {
		return fmt.Errorf("source session id is required: pass --source-session-id or set MULTICA_AGENT_SESSION_ID")
	}
	prompt, hasPrompt, err := resolveTextFlag(cmd, "prompt")
	if err != nil {
		return err
	}
	if !hasPrompt {
		return fmt.Errorf("prompt is required: pass --prompt or --prompt-stdin")
	}
	priority, _ := cmd.Flags().GetInt("priority")
	if priority < 0 || priority > 4 {
		return fmt.Errorf("--priority must be between 0 and 4")
	}
	timeoutSeconds, _ := cmd.Flags().GetInt("timeout-seconds")
	if timeoutSeconds < 0 {
		return fmt.Errorf("--timeout-seconds must be greater than or equal to 0")
	}
	metadata, err := jsonObjectFlag(cmd, "metadata")
	if err != nil {
		return err
	}

	body := map[string]any{
		"target_agent_id": args[0],
		"prompt":          prompt,
		"priority":        priority,
		"timeout_seconds": timeoutSeconds,
		"metadata":        metadata,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var resp map[string]any
	path := daemonSessionPath(client.WorkspaceID) + "/" + url.PathEscape(sourceSessionID) + "/spawn"
	if err := client.PostJSON(ctx, path, body, &resp); err != nil {
		return fmt.Errorf("spawn subagent task: %w", err)
	}
	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, resp)
	}
	task, _ := resp["task"].(map[string]any)
	session, _ := resp["session"].(map[string]any)
	cli.PrintTable(os.Stdout, []string{"TASK", "SESSION", "TARGET", "STATUS"}, [][]string{{
		truncateID(strVal(task, "id")),
		truncateID(strVal(session, "id")),
		strVal(session, "agent_id"),
		strVal(session, "status"),
	}})
	return nil
}

func runSessionInbox(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	if _, err := requireWorkspaceID(cmd); err != nil {
		return err
	}
	agentID, _ := cmd.Flags().GetString("agent-id")
	if agentID == "" {
		agentID = os.Getenv("MULTICA_AGENT_ID")
	}
	if agentID == "" {
		return fmt.Errorf("agent id is required: pass --agent-id or set MULTICA_AGENT_ID")
	}
	limit, _ := cmd.Flags().GetInt("limit")
	if limit <= 0 || limit > 200 {
		return fmt.Errorf("--limit must be between 1 and 200")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	path := daemonAgentSessionMessagesPath(client.WorkspaceID, agentID) + "/queued?limit=" + url.QueryEscape(fmt.Sprintf("%d", limit))
	var messages []map[string]any
	if err := client.GetJSON(ctx, path, &messages); err != nil {
		return fmt.Errorf("read session inbox: %w", err)
	}

	markDelivered, _ := cmd.Flags().GetBool("mark-delivered")
	if markDelivered {
		for i, msg := range messages {
			id := strVal(msg, "id")
			if id == "" {
				continue
			}
			var delivered map[string]any
			deliverPath := daemonAgentSessionMessagesPath(client.WorkspaceID, agentID) + "/" + url.PathEscape(id) + "/delivered"
			if err := client.PostJSON(ctx, deliverPath, map[string]any{}, &delivered); err != nil {
				return fmt.Errorf("mark message delivered %s: %w", id, err)
			}
			messages[i] = delivered
		}
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, messages)
	}
	rows := make([][]string, 0, len(messages))
	for _, msg := range messages {
		rows = append(rows, []string{
			truncateID(strVal(msg, "id")),
			strVal(msg, "message_type"),
			truncateID(strVal(msg, "source_session_id")),
			truncateID(strVal(msg, "target_session_id")),
			strVal(msg, "status"),
			strVal(msg, "content"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "TYPE", "SOURCE", "TARGET", "STATUS", "CONTENT"}, rows)
	return nil
}

func runSessionMessage(cmd *cobra.Command, targetSessionID string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	if _, err := requireWorkspaceID(cmd); err != nil {
		return err
	}

	content, hasContent, err := resolveTextFlag(cmd, "content")
	if err != nil {
		return err
	}
	if !hasContent {
		return fmt.Errorf("content is required: pass --content or --content-stdin")
	}

	sourceSessionID, _ := cmd.Flags().GetString("source-session-id")
	if sourceSessionID == "" {
		sourceSessionID = os.Getenv("MULTICA_AGENT_SESSION_ID")
	}
	if sourceSessionID == "" {
		return fmt.Errorf("source session id is required: pass --source-session-id or set MULTICA_AGENT_SESSION_ID")
	}

	payload, err := jsonObjectFlag(cmd, "payload")
	if err != nil {
		return err
	}
	provenance, err := jsonObjectFlag(cmd, "provenance")
	if err != nil {
		return err
	}

	body := map[string]any{
		"source_session_id": sourceSessionID,
		"message_type":      mustFlagString(cmd, "type"),
		"content":           content,
		"payload":           payload,
		"provenance":        provenance,
		"idempotency_key":   mustFlagString(cmd, "idempotency-key"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var resp map[string]any
	path := daemonSessionPath(client.WorkspaceID) + "/" + url.PathEscape(targetSessionID) + "/messages"
	if err := client.PostJSON(ctx, path, body, &resp); err != nil {
		return fmt.Errorf("send session message: %w", err)
	}
	return printSessionResult(cmd, resp)
}

func daemonSessionPath(workspaceID string) string {
	return "/api/daemon/workspaces/" + url.PathEscape(workspaceID) + "/agent-sessions"
}

func daemonAgentSessionMessagesPath(workspaceID, agentID string) string {
	return "/api/daemon/workspaces/" + url.PathEscape(workspaceID) + "/agents/" + url.PathEscape(agentID) + "/session-messages"
}

func mustFlagString(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func jsonObjectFlag(cmd *cobra.Command, name string) (json.RawMessage, error) {
	raw, _ := cmd.Flags().GetString(name)
	if raw == "" {
		raw = "{}"
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, fmt.Errorf("--%s must be a valid JSON object: %w", name, err)
	}
	return json.RawMessage(raw), nil
}

func printSessionResult(cmd *cobra.Command, result map[string]any) error {
	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, result)
	}
	cli.PrintTable(os.Stdout, []string{"ID", "STATUS", "TYPE", "CONTENT"}, [][]string{{
		truncateID(strVal(result, "id")),
		strVal(result, "status"),
		strVal(result, "message_type"),
		strVal(result, "content"),
	}})
	return nil
}
