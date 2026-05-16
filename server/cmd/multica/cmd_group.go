package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/multica-ai/multica/server/internal/cli"
	"github.com/spf13/cobra"
)

var groupCmd = &cobra.Command{
	Use:   "group",
	Short: "Work with Multica agent groups and team runtime threads",
}

var groupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agent groups",
	RunE:  runGroupList,
}

var groupCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an agent group",
	RunE:  runGroupCreate,
}

var groupMembersCmd = &cobra.Command{
	Use:   "members",
	Short: "Manage agent group members",
}

var groupMembersListCmd = &cobra.Command{
	Use:   "list <group-id>",
	Short: "List agent group members",
	Args:  exactArgs(1),
	RunE:  runGroupMembers,
}

var groupMemberAddCmd = &cobra.Command{
	Use:   "add <group-id> <agent-id>",
	Short: "Add or update an agent group member",
	Args:  exactArgs(2),
	RunE:  runGroupMemberAdd,
}

var groupMemberRemoveCmd = &cobra.Command{
	Use:   "remove <group-id> <agent-id>",
	Short: "Remove an agent from a group",
	Args:  exactArgs(2),
	RunE:  runGroupMemberRemove,
}

var groupLinksCmd = &cobra.Command{
	Use:   "links",
	Short: "Manage group-to-group delegation allowlists",
}

var groupLinksListCmd = &cobra.Command{
	Use:   "list <group-id>",
	Short: "List group delegation links",
	Args:  exactArgs(1),
	RunE:  runGroupLinksList,
}

var groupLinkAddCmd = &cobra.Command{
	Use:   "add <source-group-id> <target-group-id>",
	Short: "Allow one group to delegate to another group",
	Args:  exactArgs(2),
	RunE:  runGroupLinkAdd,
}

var groupLinkRemoveCmd = &cobra.Command{
	Use:   "remove <source-group-id> <target-group-id>",
	Short: "Remove a group delegation link",
	Args:  exactArgs(2),
	RunE:  runGroupLinkRemove,
}

var groupThreadsCmd = &cobra.Command{
	Use:   "threads",
	Short: "List or create group runtime threads",
}

var groupThreadsListCmd = &cobra.Command{
	Use:   "list <group-id>",
	Short: "List group threads",
	Args:  exactArgs(1),
	RunE:  runGroupThreadsList,
}

var groupThreadStartCmd = &cobra.Command{
	Use:   "start <group-id>",
	Short: "Create and start a group runtime thread",
	Args:  exactArgs(1),
	RunE:  runGroupThreadStart,
}

var groupThreadMessagesCmd = &cobra.Command{
	Use:   "messages <thread-id>",
	Short: "List group thread messages",
	Args:  exactArgs(1),
	RunE:  runGroupThreadMessages,
}

var groupThreadMessageCmd = &cobra.Command{
	Use:   "message <thread-id>",
	Short: "Append a message to a group thread",
	Args:  exactArgs(1),
	RunE:  runGroupThreadMessage,
}

var groupThreadDelegateCmd = &cobra.Command{
	Use:   "delegate <source-thread-id> <target-group-id>",
	Short: "Delegate a group thread task to another allowed group",
	Args:  exactArgs(2),
	RunE:  runGroupThreadDelegate,
}

var groupThreadCompleteCmd = &cobra.Command{
	Use:   "complete <thread-id>",
	Short: "Complete, fail, or cancel a group thread with a structured result",
	Args:  exactArgs(1),
	RunE:  runGroupThreadComplete,
}

var groupDelegationCancelCmd = &cobra.Command{
	Use:   "cancel <delegation-id>",
	Short: "Cancel a group delegation",
	Args:  exactArgs(1),
	RunE:  runGroupDelegationCancel,
}

func init() {
	groupCmd.AddCommand(groupListCmd)
	groupCmd.AddCommand(groupCreateCmd)
	groupCmd.AddCommand(groupMembersCmd)
	groupCmd.AddCommand(groupLinksCmd)
	groupCmd.AddCommand(groupThreadsCmd)
	groupMembersCmd.AddCommand(groupMembersListCmd)
	groupMembersCmd.AddCommand(groupMemberAddCmd)
	groupMembersCmd.AddCommand(groupMemberRemoveCmd)
	groupLinksCmd.AddCommand(groupLinksListCmd)
	groupLinksCmd.AddCommand(groupLinkAddCmd)
	groupLinksCmd.AddCommand(groupLinkRemoveCmd)
	groupThreadsCmd.AddCommand(groupThreadsListCmd)
	groupThreadsCmd.AddCommand(groupThreadStartCmd)
	groupThreadsCmd.AddCommand(groupThreadMessagesCmd)
	groupThreadsCmd.AddCommand(groupThreadMessageCmd)
	groupThreadsCmd.AddCommand(groupThreadDelegateCmd)
	groupThreadsCmd.AddCommand(groupThreadCompleteCmd)
	groupThreadsCmd.AddCommand(groupDelegationCancelCmd)

	groupListCmd.Flags().String("output", "json", "Output format: table or json")

	groupCreateCmd.Flags().String("name", "", "Group name")
	groupCreateCmd.Flags().String("coordinator-agent-id", "", "Coordinator agent ID")
	groupCreateCmd.Flags().String("description", "", "Group description")
	groupCreateCmd.Flags().String("output", "json", "Output format: table or json")

	groupMembersListCmd.Flags().String("output", "json", "Output format: table or json")
	groupMemberAddCmd.Flags().String("role", "member", "Member role: coordinator, member, reviewer, observer")
	groupMemberAddCmd.Flags().Int("position", 0, "Sort position")
	groupMemberAddCmd.Flags().String("instructions", "", "Member-specific instructions")
	groupMemberAddCmd.Flags().String("output", "json", "Output format: table or json")

	groupLinksListCmd.Flags().String("output", "json", "Output format: table or json")
	groupLinkAddCmd.Flags().String("type", "delegate", "Link type: consult, delegate, both")
	groupLinkAddCmd.Flags().String("output", "json", "Output format: table or json")

	groupDelegationCancelCmd.Flags().String("result", `{"reason":"cancelled"}`, "Cancellation result JSON object")
	groupDelegationCancelCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadsListCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadStartCmd.Flags().String("title", "", "Thread title")
	groupThreadStartCmd.Flags().String("objective", "", "Thread objective")
	groupThreadStartCmd.Flags().Bool("objective-stdin", false, "Read objective from stdin")
	groupThreadStartCmd.Flags().String("issue-id", "", "Related issue ID")
	groupThreadStartCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadMessagesCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadMessageCmd.Flags().String("content", "", "Message content")
	groupThreadMessageCmd.Flags().Bool("content-stdin", false, "Read message content from stdin")
	groupThreadMessageCmd.Flags().String("type", "message", "Message type")
	groupThreadMessageCmd.Flags().String("source-type", "agent", "Source type")
	groupThreadMessageCmd.Flags().String("source-agent-id", "", "Source agent ID")
	groupThreadMessageCmd.Flags().String("source-group-id", "", "Source group ID")
	groupThreadMessageCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadDelegateCmd.Flags().String("prompt", "", "Delegated prompt")
	groupThreadDelegateCmd.Flags().Bool("prompt-stdin", false, "Read delegated prompt from stdin")
	groupThreadDelegateCmd.Flags().String("title", "", "Target group thread title")
	groupThreadDelegateCmd.Flags().Int("depth", 0, "Current delegation depth")
	groupThreadDelegateCmd.Flags().Int("timeout-seconds", 0, "Optional delegation timeout")
	groupThreadDelegateCmd.Flags().String("output", "json", "Output format: table or json")

	groupThreadCompleteCmd.Flags().String("status", "completed", "Final status: completed, failed, cancelled")
	groupThreadCompleteCmd.Flags().String("result", "{}", "Result JSON object")
	groupThreadCompleteCmd.Flags().String("output", "json", "Output format: table or json")
}

func runGroupList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var groups []map[string]any
	if err := client.GetJSON(ctx, "/api/agent-groups?status=active", &groups); err != nil {
		return fmt.Errorf("list groups: %w", err)
	}
	return printGroupRows(cmd, groups)
}

func runGroupCreate(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	name := mustFlagString(cmd, "name")
	coordinator := mustFlagString(cmd, "coordinator-agent-id")
	if name == "" || coordinator == "" {
		return fmt.Errorf("--name and --coordinator-agent-id are required")
	}
	body := map[string]any{
		"name":                 name,
		"description":          mustFlagString(cmd, "description"),
		"coordinator_agent_id": coordinator,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var group map[string]any
	if err := client.PostJSON(ctx, "/api/agent-groups", body, &group); err != nil {
		return fmt.Errorf("create group: %w", err)
	}
	return printGroupResult(cmd, group)
}

func runGroupMembers(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var members []map[string]any
	if err := client.GetJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/members", &members); err != nil {
		return fmt.Errorf("list group members: %w", err)
	}
	return cli.PrintJSON(os.Stdout, members)
}

func runGroupMemberAdd(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	position, _ := cmd.Flags().GetInt("position")
	body := map[string]any{
		"agent_id":     args[1],
		"role":         mustFlagString(cmd, "role"),
		"position":     position,
		"instructions": mustFlagString(cmd, "instructions"),
		"metadata":     map[string]any{"source": "cli"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var member map[string]any
	if err := client.PutJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/members", body, &member); err != nil {
		return fmt.Errorf("add group member: %w", err)
	}
	return cli.PrintJSON(os.Stdout, member)
}

func runGroupMemberRemove(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := client.DeleteJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/members/"+url.PathEscape(args[1])); err != nil {
		return fmt.Errorf("remove group member: %w", err)
	}
	return nil
}

func runGroupLinksList(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var links []map[string]any
	if err := client.GetJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/links", &links); err != nil {
		return fmt.Errorf("list group links: %w", err)
	}
	return cli.PrintJSON(os.Stdout, links)
}

func runGroupLinkAdd(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	body := map[string]any{
		"target_group_id": args[1],
		"link_type":       mustFlagString(cmd, "type"),
		"status":          "active",
		"metadata":        map[string]any{"source": "cli"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var link map[string]any
	if err := client.PutJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/links", body, &link); err != nil {
		return fmt.Errorf("add group link: %w", err)
	}
	return cli.PrintJSON(os.Stdout, link)
}

func runGroupLinkRemove(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := client.DeleteJSON(ctx, "/api/agent-groups/"+url.PathEscape(args[0])+"/links/"+url.PathEscape(args[1])); err != nil {
		return fmt.Errorf("remove group link: %w", err)
	}
	return nil
}

func runGroupThreadsList(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var threads []map[string]any
	path := "/api/agent-group-threads?group_id=" + url.QueryEscape(args[0])
	if err := client.GetJSON(ctx, path, &threads); err != nil {
		return fmt.Errorf("list group threads: %w", err)
	}
	return cli.PrintJSON(os.Stdout, threads)
}

func runGroupThreadStart(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	objective := mustFlagString(cmd, "objective")
	if stdin, _ := cmd.Flags().GetBool("objective-stdin"); stdin {
		data, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return err
		}
		objective = string(data)
	}
	if objective == "" {
		return fmt.Errorf("--objective or --objective-stdin is required")
	}
	body := map[string]any{
		"group_id":  args[0],
		"title":     mustFlagString(cmd, "title"),
		"objective": objective,
		"issue_id":  mustFlagString(cmd, "issue-id"),
		"start":     true,
		"metadata":  map[string]any{"source": "cli"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var resp map[string]any
	if err := client.PostJSON(ctx, "/api/agent-group-threads", body, &resp); err != nil {
		return fmt.Errorf("start group thread: %w", err)
	}
	return cli.PrintJSON(os.Stdout, resp)
}

func runGroupThreadMessages(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var messages []map[string]any
	if err := client.GetJSON(ctx, "/api/agent-group-threads/"+url.PathEscape(args[0])+"/messages", &messages); err != nil {
		return fmt.Errorf("list group thread messages: %w", err)
	}
	return cli.PrintJSON(os.Stdout, messages)
}

func runGroupThreadMessage(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	content := mustFlagString(cmd, "content")
	if stdin, _ := cmd.Flags().GetBool("content-stdin"); stdin {
		data, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return err
		}
		content = string(data)
	}
	if content == "" {
		return fmt.Errorf("--content or --content-stdin is required")
	}
	body := map[string]any{
		"content":         content,
		"message_type":    mustFlagString(cmd, "type"),
		"source_type":     mustFlagString(cmd, "source-type"),
		"source_agent_id": mustFlagString(cmd, "source-agent-id"),
		"source_group_id": mustFlagString(cmd, "source-group-id"),
		"provenance":      map[string]any{"source": "cli"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var resp map[string]any
	if err := client.PostJSON(ctx, "/api/agent-group-threads/"+url.PathEscape(args[0])+"/messages", body, &resp); err != nil {
		return fmt.Errorf("append group thread message: %w", err)
	}
	return cli.PrintJSON(os.Stdout, resp)
}

func runGroupThreadDelegate(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	prompt := mustFlagString(cmd, "prompt")
	if stdin, _ := cmd.Flags().GetBool("prompt-stdin"); stdin {
		data, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return err
		}
		prompt = string(data)
	}
	if prompt == "" {
		return fmt.Errorf("--prompt or --prompt-stdin is required")
	}
	depth, _ := cmd.Flags().GetInt("depth")
	timeout, _ := cmd.Flags().GetInt("timeout-seconds")
	body := map[string]any{
		"target_group_id": args[1],
		"prompt":          prompt,
		"title":           mustFlagString(cmd, "title"),
		"depth":           depth,
		"timeout_seconds": timeout,
		"metadata":        map[string]any{"source": "cli"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var resp map[string]any
	if err := client.PostJSON(ctx, "/api/agent-group-threads/"+url.PathEscape(args[0])+"/delegate", body, &resp); err != nil {
		return fmt.Errorf("delegate group thread: %w", err)
	}
	return cli.PrintJSON(os.Stdout, resp)
}

func runGroupThreadComplete(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	result, err := jsonObjectFlag(cmd, "result")
	if err != nil {
		return err
	}
	body := map[string]any{
		"status": mustFlagString(cmd, "status"),
		"result": result,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var resp map[string]any
	if err := client.PostJSON(ctx, "/api/agent-group-threads/"+url.PathEscape(args[0])+"/complete", body, &resp); err != nil {
		return fmt.Errorf("complete group thread: %w", err)
	}
	return cli.PrintJSON(os.Stdout, resp)
}

func runGroupDelegationCancel(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	result, err := jsonObjectFlag(cmd, "result")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var resp map[string]any
	if err := client.PostJSON(ctx, "/api/agent-delegations/"+url.PathEscape(args[0])+"/cancel", map[string]any{"result": result}, &resp); err != nil {
		return fmt.Errorf("cancel group delegation: %w", err)
	}
	return cli.PrintJSON(os.Stdout, resp)
}

func printGroupRows(cmd *cobra.Command, groups []map[string]any) error {
	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, groups)
	}
	rows := make([][]string, 0, len(groups))
	for _, group := range groups {
		rows = append(rows, []string{truncateID(strVal(group, "id")), strVal(group, "name"), truncateID(strVal(group, "coordinator_agent_id")), strVal(group, "status")})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "NAME", "COORDINATOR", "STATUS"}, rows)
	return nil
}

func printGroupResult(cmd *cobra.Command, group map[string]any) error {
	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, group)
	}
	cli.PrintTable(os.Stdout, []string{"ID", "NAME", "COORDINATOR", "STATUS"}, [][]string{{
		truncateID(strVal(group, "id")),
		strVal(group, "name"),
		truncateID(strVal(group, "coordinator_agent_id")),
		strVal(group, "status"),
	}})
	return nil
}
