import { queryOptions } from "@tanstack/react-query";
import { api } from "../api";
import type {
  AgentGroupInstructionFileName,
  AgentProfileFileName,
} from "../types";

export const agentTaskSnapshotKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-task-snapshot"] as const,
  list: (wsId: string) => [...agentTaskSnapshotKeys.all(wsId), "list"] as const,
};

export const agentActivityKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-activity"] as const,
  last30d: (wsId: string) => [...agentActivityKeys.all(wsId), "30d"] as const,
};

export const agentRunCountsKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-run-counts"] as const,
  last30d: (wsId: string) => [...agentRunCountsKeys.all(wsId), "30d"] as const,
};

// Workspace-scoped agent task snapshot — every active task plus each agent's
// most recent terminal task. This is the single shared source of truth that
// powers per-agent presence derivation across the app. One fetch per
// workspace; all agent dots / hover cards / list rows derive presence from
// this cache with zero additional network traffic.
//
// The 30s staleTime is a safety net only; the primary freshness signal is
// WS task events, which invalidate this query immediately. Without WS,
// presence still updates within 30s on focus / mount.
export function agentTaskSnapshotOptions(wsId: string) {
  return queryOptions({
    queryKey: agentTaskSnapshotKeys.list(wsId),
    queryFn: () => api.getAgentTaskSnapshot(),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

// Workspace-wide daily task activity for the last 30 days, anchored on
// completed_at. One fetch backs both the Agents-list sparkline (which
// only uses the trailing 7 buckets via `summarizeActivityWindow`) and
// the agent detail "Last 30 days" panel. WS task lifecycle events
// invalidate this query in useRealtimeSync; the staleTime is a
// tab-focus safety net.
export function agentActivity30dOptions(wsId: string) {
  return queryOptions({
    queryKey: agentActivityKeys.last30d(wsId),
    queryFn: () => api.getWorkspaceAgentActivity30d(),
    staleTime: 60 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

// Workspace-wide 30-day run counts for the Agents-list RUNS column. Same
// single-fetch / WS-invalidate pattern as activity24hOptions.
export function agentRunCounts30dOptions(wsId: string) {
  return queryOptions({
    queryKey: agentRunCountsKeys.last30d(wsId),
    queryFn: () => api.getWorkspaceAgentRunCounts(),
    staleTime: 60 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export const agentTasksKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-tasks"] as const,
  detail: (wsId: string, agentId: string) =>
    [...agentTasksKeys.all(wsId), agentId] as const,
};

export const agentProfileKeys = {
  all: (wsId: string, agentId: string) =>
    ["workspaces", wsId, "agents", agentId, "profile"] as const,
  files: (wsId: string, agentId: string) =>
    [...agentProfileKeys.all(wsId, agentId), "files"] as const,
  revisions: (wsId: string, agentId: string, fileName: string) =>
    [...agentProfileKeys.files(wsId, agentId), fileName, "revisions"] as const,
  workspace: (wsId: string, agentId: string) =>
    [...agentProfileKeys.all(wsId, agentId), "workspace"] as const,
};

export const agentSessionKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-sessions"] as const,
  list: (wsId: string, agentId: string) =>
    [...agentSessionKeys.all(wsId), "agent", agentId] as const,
  messages: (wsId: string, sessionId: string) =>
    [...agentSessionKeys.all(wsId), sessionId, "messages"] as const,
};

export const agentGroupKeys = {
  all: (wsId: string) => ["workspaces", wsId, "agent-groups"] as const,
  list: (wsId: string) => [...agentGroupKeys.all(wsId), "list"] as const,
  members: (wsId: string, groupId: string) =>
    [...agentGroupKeys.all(wsId), groupId, "members"] as const,
  instructionFiles: (wsId: string, groupId: string) =>
    [...agentGroupKeys.all(wsId), groupId, "instruction-files"] as const,
  instructionFileRevisions: (wsId: string, groupId: string, fileName: string) =>
    [
      ...agentGroupKeys.instructionFiles(wsId, groupId),
      fileName,
      "revisions",
    ] as const,
  links: (wsId: string, groupId: string) =>
    [...agentGroupKeys.all(wsId), groupId, "links"] as const,
  threads: (wsId: string, groupId?: string) =>
    [...agentGroupKeys.all(wsId), "threads", groupId ?? "all"] as const,
  messages: (wsId: string, threadId: string) =>
    [...agentGroupKeys.all(wsId), "threads", threadId, "messages"] as const,
  delegations: (wsId: string, threadId: string) =>
    [...agentGroupKeys.all(wsId), "threads", threadId, "delegations"] as const,
};

// All tasks for a single agent (the agent detail page consumer). Powers both
// the inspector's 7-day throughput stats and the Tasks tab list — shared so
// they don't fetch twice. WS task events invalidate this via the existing
// task-prefix invalidation in useRealtimeSync.
export function agentTasksOptions(wsId: string, agentId: string) {
  return queryOptions({
    queryKey: agentTasksKeys.detail(wsId, agentId),
    queryFn: () => api.listAgentTasks(agentId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

// Agent templates are workspace-independent: a static catalog served from
// the server's embedded JSON. Cache effectively forever — the only way the
// list / detail change is a server deploy, and a hard reload picks that up.
export const agentTemplateKeys = {
  all: () => ["agent-templates"] as const,
  list: () => [...agentTemplateKeys.all(), "list"] as const,
  detail: (slug: string) =>
    [...agentTemplateKeys.all(), "detail", slug] as const,
};

export function agentTemplateListOptions() {
  return queryOptions({
    queryKey: agentTemplateKeys.list(),
    queryFn: () => api.listAgentTemplates(),
    staleTime: Infinity,
    gcTime: 30 * 60 * 1000,
  });
}

export function agentTemplateDetailOptions(slug: string) {
  return queryOptions({
    queryKey: agentTemplateKeys.detail(slug),
    queryFn: () => api.getAgentTemplate(slug),
    staleTime: Infinity,
    gcTime: 30 * 60 * 1000,
  });
}

export function agentProfileFilesOptions(wsId: string, agentId: string) {
  return queryOptions({
    queryKey: agentProfileKeys.files(wsId, agentId),
    queryFn: () => api.listAgentProfileFiles(wsId, agentId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export function agentProfileFileRevisionsOptions(
  wsId: string,
  agentId: string,
  fileName: AgentProfileFileName,
) {
  return queryOptions({
    queryKey: agentProfileKeys.revisions(wsId, agentId, fileName),
    queryFn: () => api.listAgentProfileFileRevisions(wsId, agentId, fileName),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export function agentWorkspaceOptions(wsId: string, agentId: string) {
  return queryOptions({
    queryKey: agentProfileKeys.workspace(wsId, agentId),
    queryFn: () => api.getAgentWorkspace(wsId, agentId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    retry: false,
  });
}

export function agentSessionsOptions(wsId: string, agentId: string) {
  return queryOptions({
    queryKey: agentSessionKeys.list(wsId, agentId),
    queryFn: () =>
      api.listAgentSessions(wsId, { agent_id: agentId, limit: 50 }),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export function agentSessionMessagesOptions(wsId: string, sessionId: string) {
  return queryOptions({
    queryKey: agentSessionKeys.messages(wsId, sessionId),
    queryFn: () => api.listAgentSessionMessages(wsId, sessionId),
    staleTime: 10 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!sessionId,
  });
}

export function agentGroupsOptions(wsId: string) {
  return queryOptions({
    queryKey: agentGroupKeys.list(wsId),
    queryFn: () => api.listAgentGroups(wsId, { status: "active" }),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export function agentGroupMembersOptions(wsId: string, groupId: string) {
  return queryOptions({
    queryKey: agentGroupKeys.members(wsId, groupId),
    queryFn: () => api.listAgentGroupMembers(wsId, groupId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!groupId,
  });
}

export function agentGroupInstructionFilesOptions(
  wsId: string,
  groupId: string,
) {
  return queryOptions({
    queryKey: agentGroupKeys.instructionFiles(wsId, groupId),
    queryFn: () => api.listAgentGroupInstructionFiles(wsId, groupId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!groupId,
  });
}

export function agentGroupInstructionFileRevisionsOptions(
  wsId: string,
  groupId: string,
  fileName: AgentGroupInstructionFileName,
) {
  return queryOptions({
    queryKey: agentGroupKeys.instructionFileRevisions(wsId, groupId, fileName),
    queryFn: () =>
      api.listAgentGroupInstructionFileRevisions(wsId, groupId, fileName),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!groupId,
  });
}

export function agentGroupLinksOptions(wsId: string, groupId: string) {
  return queryOptions({
    queryKey: agentGroupKeys.links(wsId, groupId),
    queryFn: () => api.listAgentGroupLinks(wsId, groupId),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!groupId,
  });
}

export function agentGroupThreadsOptions(wsId: string, groupId?: string) {
  return queryOptions({
    queryKey: agentGroupKeys.threads(wsId, groupId),
    queryFn: () =>
      api.listAgentGroupThreads(wsId, { group_id: groupId, limit: 50 }),
    staleTime: 30 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!groupId,
  });
}

export function agentGroupMessagesOptions(wsId: string, threadId: string) {
  return queryOptions({
    queryKey: agentGroupKeys.messages(wsId, threadId),
    queryFn: () => api.listAgentGroupMessages(wsId, threadId),
    staleTime: 10 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!threadId,
  });
}

export function agentGroupDelegationsOptions(wsId: string, threadId: string) {
  return queryOptions({
    queryKey: agentGroupKeys.delegations(wsId, threadId),
    queryFn: () => api.listAgentGroupThreadDelegations(wsId, threadId),
    staleTime: 10 * 1000,
    gcTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
    enabled: !!threadId,
  });
}
