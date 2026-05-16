"use client";

import { useMemo, useState } from "react";
import { Loader2, RefreshCw, Users } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import {
  agentGroupLinksOptions,
  agentGroupMembersOptions,
  agentGroupThreadsOptions,
  agentGroupsOptions,
} from "@multica/core/agents";
import { useWorkspaceId } from "@multica/core/hooks";
import { agentListOptions } from "@multica/core/workspace/queries";
import type { Agent } from "@multica/core/types";
import { Badge } from "@multica/ui/components/ui/badge";
import { Button } from "@multica/ui/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@multica/ui/components/ui/empty";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@multica/ui/components/ui/item";
import { ScrollArea } from "@multica/ui/components/ui/scroll-area";
import {
  Status,
  StatusIndicator,
  StatusLabel,
} from "@multica/ui/components/ui/status";

export function GroupsTab({ agent }: { agent: Agent; canEdit: boolean }) {
  const wsId = useWorkspaceId();
  const [selectedGroupId, setSelectedGroupId] = useState("");

  const {
    data: groups = [],
    isLoading,
    refetch,
  } = useQuery(agentGroupsOptions(wsId));
  const { data: agents = [] } = useQuery(agentListOptions(wsId));

  const agentGroups = useMemo(
    () => groups.filter((group) => group.coordinator_agent_id === agent.id),
    [agent.id, groups],
  );
  const selectedGroup =
    agentGroups.find((group) => group.id === selectedGroupId) ??
    agentGroups[0] ??
    null;
  const effectiveGroupId = selectedGroup?.id ?? "";

  const { data: members = [] } = useQuery(
    agentGroupMembersOptions(wsId, effectiveGroupId),
  );
  const { data: links = [] } = useQuery(
    agentGroupLinksOptions(wsId, effectiveGroupId),
  );
  const { data: threads = [] } = useQuery(
    agentGroupThreadsOptions(wsId, effectiveGroupId),
  );
  return (
    <div className="flex h-full flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-sm font-medium">Agent groups</p>
          <p className="mt-1 text-xs text-muted-foreground">
            Coordinate team threads through this agent.
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => refetch()}
        >
          <RefreshCw className="h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>

      {isLoading ? (
        <div className="flex h-48 items-center justify-center text-sm text-muted-foreground">
          <Loader2 className="mr-2 h-4 w-4 animate-spin" />
          Loading groups...
        </div>
      ) : agentGroups.length === 0 ? (
        <Empty className="h-48 border">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <Users />
            </EmptyMedia>
            <EmptyTitle>No coordinator groups</EmptyTitle>
            <EmptyDescription>
              Groups coordinated by this agent will show assigned conversations
              here.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className="grid min-h-0 flex-1 gap-4 md:grid-cols-[260px_minmax(0,1fr)]">
          <ScrollArea className="min-h-0 rounded-md border">
            <ItemGroup className="gap-0 p-2" data-size="sm">
              {agentGroups.map((group) => (
                <Item
                  key={group.id}
                  variant={effectiveGroupId === group.id ? "muted" : "default"}
                  size="sm"
                  render={
                    <button
                      type="button"
                      onClick={() => setSelectedGroupId(group.id)}
                    />
                  }
                >
                  <ItemContent>
                    <ItemTitle>{group.name}</ItemTitle>
                    <ItemDescription>
                      {group.coordination_mode} · max depth {group.max_depth}
                    </ItemDescription>
                  </ItemContent>
                </Item>
              ))}
            </ItemGroup>
          </ScrollArea>

          <div className="flex min-h-0 flex-col gap-4">
            {selectedGroup && (
              <div className="rounded-md border p-3">
                <div className="flex items-center justify-between gap-3">
                  <div>
                    <p className="text-sm font-medium">{selectedGroup.name}</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      Coordinator: {agent.name}
                    </p>
                  </div>
                  <GroupStatusLabel status={selectedGroup.status} />
                </div>
                <div className="mt-3 flex flex-wrap gap-2">
                  {members.map((member) => {
                    const memberAgent = agents.find(
                      (a) => a.id === member.agent_id,
                    );
                    return (
                      <Badge key={member.id} variant="outline">
                        {memberAgent?.name ?? member.agent_id.slice(0, 8)} ·{" "}
                        {member.role}
                      </Badge>
                    );
                  })}
                </div>
                {links.length > 0 && (
                  <div className="mt-3 flex flex-wrap gap-2">
                    {links.map((link) => {
                      const target = groups.find(
                        (g) => g.id === link.target_group_id,
                      );
                      return (
                        <Badge key={link.id} variant="secondary">
                          delegates to{" "}
                          {target?.name ?? link.target_group_id.slice(0, 8)}
                        </Badge>
                      );
                    })}
                  </div>
                )}
              </div>
            )}

            <ScrollArea className="min-h-0 rounded-md border">
              {threads.length === 0 ? (
                <Empty className="min-h-48 border-0">
                  <EmptyHeader>
                    <EmptyMedia variant="icon">
                      <Users />
                    </EmptyMedia>
                    <EmptyTitle>No group threads yet</EmptyTitle>
                    <EmptyDescription>
                      Assigned group conversations will appear here.
                    </EmptyDescription>
                  </EmptyHeader>
                </Empty>
              ) : (
                <ItemGroup className="gap-1 p-2" data-size="sm">
                  {threads.map((thread) => (
                    <Item key={thread.id} variant="outline" size="sm">
                      <ItemContent>
                        <ItemTitle>{thread.title || thread.objective}</ItemTitle>
                        <ItemDescription>{thread.objective}</ItemDescription>
                      </ItemContent>
                      <GroupStatusLabel status={thread.status} />
                    </Item>
                  ))}
                </ItemGroup>
              )}
            </ScrollArea>
          </div>
        </div>
      )}
    </div>
  );
}

function GroupStatusLabel({ status }: { status: string }) {
  return (
    <Status status={toUiStatus(status)}>
      <StatusIndicator />
      <StatusLabel>{status}</StatusLabel>
    </Status>
  );
}

function toUiStatus(status: string) {
  if (status === "failed" || status === "cancelled" || status === "archived") {
    return "offline";
  }
  if (status === "running" || status === "completed" || status === "active") {
    return "online";
  }
  if (status === "queued" || status === "pending") return "degraded";
  return "maintenance";
}
