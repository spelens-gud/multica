"use client";

import { useEffect, useMemo, useState } from "react";
import {
  Loader2,
  MessageSquare,
  RefreshCw,
  SendHorizontal,
} from "lucide-react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@multica/core/api";
import {
  agentSessionKeys,
  agentSessionMessagesOptions,
  agentSessionsOptions,
} from "@multica/core/agents";
import { useWorkspaceId } from "@multica/core/hooks";
import { agentListOptions } from "@multica/core/workspace/queries";
import type { Agent, AgentSession } from "@multica/core/types";
import { Badge } from "@multica/ui/components/ui/badge";
import { Button } from "@multica/ui/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@multica/ui/components/ui/empty";
import { Input } from "@multica/ui/components/ui/input";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@multica/ui/components/ui/select";
import { Textarea } from "@multica/ui/components/ui/textarea";

export function SessionsTab({ agent }: { agent: Agent }) {
  const wsId = useWorkspaceId();
  const qc = useQueryClient();
  const [selectedId, setSelectedId] = useState("");
  const [message, setMessage] = useState("");
  const [targetAgentId, setTargetAgentId] = useState("");
  const [spawnPrompt, setSpawnPrompt] = useState("");
  const [timeoutSeconds, setTimeoutSeconds] = useState(0);
  const [sending, setSending] = useState(false);
  const [spawning, setSpawning] = useState(false);

  const {
    data: sessions = [],
    isLoading,
    refetch,
  } = useQuery(agentSessionsOptions(wsId, agent.id));
  const { data: agents = [] } = useQuery(agentListOptions(wsId));

  useEffect(() => {
    if (!selectedId && sessions.length > 0) {
      setSelectedId(sessions[0]!.id);
    }
    if (
      selectedId &&
      sessions.length > 0 &&
      !sessions.some((s) => s.id === selectedId)
    ) {
      setSelectedId(sessions[0]!.id);
    }
  }, [selectedId, sessions]);

  const selected = useMemo(
    () => sessions.find((session) => session.id === selectedId) ?? null,
    [selectedId, sessions],
  );
  const messagesQuery = useQuery(agentSessionMessagesOptions(wsId, selectedId));
  const messages = messagesQuery.data ?? [];
  const spawnTargets = agents.filter(
    (a) => !a.archived_at && a.id !== agent.id,
  );

  useEffect(() => {
    if (!targetAgentId && spawnTargets.length > 0) {
      setTargetAgentId(spawnTargets[0]!.id);
    }
  }, [spawnTargets, targetAgentId]);

  const handleSend = async () => {
    if (!selected || !message.trim()) return;
    setSending(true);
    try {
      await api.sendAgentSessionMessage(wsId, selected.id, {
        message_type: "request",
        content: message.trim(),
        provenance: { source: "agent_detail_sessions_tab" },
      });
      setMessage("");
      await Promise.all([
        qc.invalidateQueries({
          queryKey: agentSessionKeys.messages(wsId, selected.id),
        }),
        qc.invalidateQueries({
          queryKey: agentSessionKeys.list(wsId, agent.id),
        }),
      ]);
      toast.success("Message queued");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to send message");
    } finally {
      setSending(false);
    }
  };

  const handleSpawn = async () => {
    if (!selected || !targetAgentId || !spawnPrompt.trim()) return;
    setSpawning(true);
    try {
      const resp = await api.spawnAgentSession(wsId, selected.id, {
        target_agent_id: targetAgentId,
        prompt: spawnPrompt.trim(),
        priority: 2,
        timeout_seconds: timeoutSeconds,
        metadata: { source: "agent_detail_sessions_tab" },
      });
      setSpawnPrompt("");
      await qc.invalidateQueries({
        queryKey: agentSessionKeys.list(wsId, resp.session.agent_id),
      });
      toast.success("Subagent task spawned");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to spawn subagent");
    } finally {
      setSpawning(false);
    }
  };

  return (
    <div className="flex h-full flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-sm font-medium">Agent sessions</p>
          <p className="mt-1 text-xs text-muted-foreground">
            Inspect Multica runtime sessions and A2A messages for this agent.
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
          Loading sessions
        </div>
      ) : sessions.length === 0 ? (
        <Empty className="h-48 border bg-muted/20">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <MessageSquare />
            </EmptyMedia>
            <EmptyTitle>No sessions yet</EmptyTitle>
            <EmptyDescription>
              Sessions appear after this agent runs a task, opens chat, or
              participates in A2A.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className="grid min-h-[460px] gap-3 md:grid-cols-[260px_minmax(0,1fr)]">
          <ScrollArea className="min-h-0 rounded-md border bg-background">
            <ItemGroup className="gap-1 p-2" data-size="sm">
              {sessions.map((session) => (
                <SessionButton
                  key={session.id}
                  session={session}
                  active={session.id === selectedId}
                  onClick={() => setSelectedId(session.id)}
                />
              ))}
            </ItemGroup>
          </ScrollArea>

          <div className="flex min-h-0 flex-col rounded-md border bg-background">
            {selected ? (
              <>
                <div className="flex shrink-0 flex-wrap items-center gap-2 border-b px-3 py-2">
                  <Badge variant="secondary">{selected.kind}</Badge>
                  <SessionStatusLabel status={selected.status} />
                  <span className="truncate font-mono text-xs text-muted-foreground">
                    {selected.session_key}
                  </span>
                </div>

                <ScrollArea className="flex-1">
                  {messagesQuery.isLoading ? (
                    <div className="flex h-32 items-center justify-center text-sm text-muted-foreground">
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Loading messages
                    </div>
                  ) : messages.length === 0 ? (
                    <Empty className="h-32 border-0">
                      <EmptyHeader>
                        <EmptyTitle>No messages in this session</EmptyTitle>
                      </EmptyHeader>
                    </Empty>
                  ) : (
                    <ItemGroup className="gap-2 p-3">
                      {messages.map((msg) => (
                        <Item key={msg.id} variant="outline" className="bg-muted/20">
                          <ItemContent>
                            <div className="flex flex-wrap items-center gap-2">
                              <Badge variant="outline">{msg.message_type}</Badge>
                              <Badge variant="secondary">{msg.status}</Badge>
                              <span className="text-xs text-muted-foreground">
                                {formatDate(msg.created_at)}
                              </span>
                            </div>
                            <ItemDescription className="whitespace-pre-wrap text-sm leading-6 text-foreground">
                              {msg.content || "(empty)"}
                            </ItemDescription>
                          </ItemContent>
                        </Item>
                      ))}
                    </ItemGroup>
                  )}
                </ScrollArea>

                <div className="shrink-0 border-t p-3">
                  <div className="mb-3 rounded-md border bg-muted/20 p-3">
                    <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                      <p className="text-xs font-medium">Spawn subagent</p>
                      <div className="flex items-center gap-2">
                        <Select
                          value={targetAgentId}
                          onValueChange={(value) =>
                            value && setTargetAgentId(value)
                          }
                        >
                          <SelectTrigger className="w-44" size="sm">
                            <SelectValue placeholder="Target agent..." />
                          </SelectTrigger>
                          <SelectContent>
                            {spawnTargets.map((target) => (
                              <SelectItem key={target.id} value={target.id}>
                                {target.name}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <Input
                          type="number"
                          min={0}
                          value={timeoutSeconds}
                          onChange={(e) =>
                            setTimeoutSeconds(
                              Math.max(0, Number(e.target.value) || 0),
                            )
                          }
                          className="h-8 w-28 text-xs"
                          aria-label="Timeout seconds"
                          placeholder="Timeout"
                        />
                      </div>
                    </div>
                    <div className="flex gap-2">
                      <Textarea
                        value={spawnPrompt}
                        onChange={(e) => setSpawnPrompt(e.target.value)}
                        placeholder="Delegate a bounded task to another agent..."
                        className="min-h-16 resize-none text-sm"
                      />
                      <Button
                        type="button"
                        size="sm"
                        className="h-16 shrink-0"
                        disabled={
                          !selected ||
                          !targetAgentId ||
                          !spawnPrompt.trim() ||
                          spawning
                        }
                        onClick={handleSpawn}
                      >
                        {spawning ? (
                          <Loader2 className="h-3.5 w-3.5 animate-spin" />
                        ) : (
                          "Spawn"
                        )}
                      </Button>
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <Textarea
                      value={message}
                      onChange={(e) => setMessage(e.target.value)}
                      placeholder="Send an A2A request into this session..."
                      className="min-h-20 resize-none text-sm"
                    />
                    <Button
                      type="button"
                      size="icon"
                      className="h-20 w-10 shrink-0"
                      disabled={!message.trim() || sending}
                      onClick={handleSend}
                    >
                      {sending ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <SendHorizontal className="h-4 w-4" />
                      )}
                    </Button>
                  </div>
                </div>
              </>
            ) : null}
          </div>
        </div>
      )}
    </div>
  );
}

function SessionButton({
  session,
  active,
  onClick,
}: {
  session: AgentSession;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <Item
      variant={active ? "muted" : "default"}
      size="sm"
      render={<button type="button" onClick={onClick} />}
    >
      <ItemContent>
        <ItemTitle className="text-xs">{session.kind}</ItemTitle>
        <ItemDescription className="truncate font-mono text-[11px]">
          {session.session_key}
        </ItemDescription>
        <ItemDescription className="text-[11px]">
          {formatDate(session.updated_at)}
        </ItemDescription>
      </ItemContent>
      <SessionStatusLabel status={session.status} />
    </Item>
  );
}

function SessionStatusLabel({ status }: { status: string }) {
  return (
    <Status status={toUiStatus(status)}>
      <StatusIndicator />
      <StatusLabel>{status}</StatusLabel>
    </Status>
  );
}

function toUiStatus(status: string) {
  if (status === "failed" || status === "cancelled") return "offline";
  if (status === "running" || status === "completed") return "online";
  if (status === "queued" || status === "pending") return "degraded";
  return "maintenance";
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}
