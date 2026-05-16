"use client";

import { useEffect, useMemo, useState } from "react";
import { FileText, History, Loader2, RefreshCw, Save } from "lucide-react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@multica/core/api";
import {
  agentProfileFileRevisionsOptions,
  agentProfileFilesOptions,
  agentProfileKeys,
  agentWorkspaceOptions,
} from "@multica/core/agents";
import { useWorkspaceId } from "@multica/core/hooks";
import type { Agent, AgentProfileFileName } from "@multica/core/types";
import { Badge } from "@multica/ui/components/ui/badge";
import { Button } from "@multica/ui/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@multica/ui/components/ui/empty";
import { ScrollArea } from "@multica/ui/components/ui/scroll-area";
import {
  Status,
  StatusIndicator,
  StatusLabel,
} from "@multica/ui/components/ui/status";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@multica/ui/components/ui/tabs";
import { Textarea } from "@multica/ui/components/ui/textarea";
import { Markdown } from "../../../common/markdown";

const PROFILE_FILES: {
  name: AgentProfileFileName;
  label: string;
  description: string;
}[] = [
  {
    name: "SOUL.md",
    label: "SOUL",
    description: "Agent identity and operating persona.",
  },
  {
    name: "AGENTS.md",
    label: "AGENTS",
    description: "Runtime instructions merged into task context.",
  },
  {
    name: "TOOLS.md",
    label: "TOOLS",
    description: "Tool and MCP usage contract.",
  },
  {
    name: "USER.md",
    label: "USER",
    description: "User preferences and collaboration notes.",
  },
  {
    name: "IDENTITY.md",
    label: "IDENTITY",
    description: "Stable identity facts and boundaries.",
  },
  {
    name: "HEARTBEAT.md",
    label: "HEARTBEAT",
    description: "Heartbeat and proactive follow-up rules.",
  },
];

const DEFAULT_CONTENT: Record<AgentProfileFileName, string> = {
  "SOUL.md": "# SOUL\n\n",
  "AGENTS.md": "# Agent Runtime Instructions\n\n",
  "TOOLS.md": "# Tools\n\n",
  "USER.md": "# User Context\n\n",
  "IDENTITY.md": "# Identity\n\n",
  "HEARTBEAT.md": "# Heartbeat\n\n",
};

export function ProfileFilesTab({
  agent,
  canEdit,
  onDirtyChange,
}: {
  agent: Agent;
  canEdit: boolean;
  onDirtyChange?: (dirty: boolean) => void;
}) {
  const wsId = useWorkspaceId();
  const qc = useQueryClient();
  const [selected, setSelected] = useState<AgentProfileFileName>("SOUL.md");
  const [draft, setDraft] = useState("");
  const [saving, setSaving] = useState(false);

  const {
    data: files = [],
    isLoading,
    refetch,
  } = useQuery(agentProfileFilesOptions(wsId, agent.id));
  const { data: revisions = [] } = useQuery(
    agentProfileFileRevisionsOptions(wsId, agent.id, selected),
  );
  const workspaceQuery = useQuery(agentWorkspaceOptions(wsId, agent.id));

  const fileByName = useMemo(
    () => new Map(files.map((file) => [file.file_name, file])),
    [files],
  );
  const current = fileByName.get(selected);
  const persisted = current?.content ?? "";
  const initial = persisted || DEFAULT_CONTENT[selected];
  const dirty = draft !== initial;

  useEffect(() => {
    setDraft(initial);
  }, [agent.id, selected, initial]);

  useEffect(() => {
    onDirtyChange?.(dirty);
  }, [dirty, onDirtyChange]);

  const handleSave = async () => {
    setSaving(true);
    try {
      await api.upsertAgentProfileFile(wsId, agent.id, selected, {
        content: draft,
        metadata: { source: "agent_detail_profile_tab" },
      });
      await qc.invalidateQueries({
        queryKey: agentProfileKeys.files(wsId, agent.id),
      });
      await qc.invalidateQueries({
        queryKey: agentProfileKeys.revisions(wsId, agent.id, selected),
      });
      toast.success(`${selected} saved`);
    } catch (e) {
      toast.error(
        e instanceof Error ? e.message : "Failed to save profile file",
      );
    } finally {
      setSaving(false);
    }
  };

  const handleRestore = async (revisionId: string) => {
    setSaving(true);
    try {
      const restored = await api.restoreAgentProfileFileRevision(
        wsId,
        agent.id,
        selected,
        revisionId,
      );
      setDraft(restored.content || DEFAULT_CONTENT[selected]);
      await Promise.all([
        qc.invalidateQueries({
          queryKey: agentProfileKeys.files(wsId, agent.id),
        }),
        qc.invalidateQueries({
          queryKey: agentProfileKeys.revisions(wsId, agent.id, selected),
        }),
      ]);
      toast.success(`${selected} restored`);
    } catch (e) {
      toast.error(
        e instanceof Error ? e.message : "Failed to restore revision",
      );
    } finally {
      setSaving(false);
    }
  };

  const workspace = workspaceQuery.data;
  const status = workspace?.status ?? "pending";
  const workspaceStatus =
    status === "materialized"
      ? "online"
      : status === "error"
        ? "offline"
        : "degraded";

  return (
    <div className="flex h-full flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-sm font-medium">Agent profile files</p>
          <p className="mt-1 text-xs text-muted-foreground">
            These files are materialized into the agent workspace and injected
            into each task run.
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

      <div className="rounded-md border bg-muted/20 p-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-medium">Workspace status</span>
          <Status status={workspaceStatus}>
            <StatusIndicator />
            <StatusLabel>{status}</StatusLabel>
          </Status>
          {workspace?.last_materialized_at && (
            <span className="text-xs text-muted-foreground">
              Last materialized {formatDate(workspace.last_materialized_at)}
            </span>
          )}
        </div>
        {workspace?.last_error && (
          <p className="mt-2 text-xs text-destructive">
            {workspace.last_error}
          </p>
        )}
      </div>

      <div className="grid gap-3 md:grid-cols-[180px_minmax(0,1fr)]">
        <ScrollArea className="min-w-0 md:max-h-[420px]">
          <div className="flex flex-row gap-2 pb-1 md:flex-col md:pb-0">
            {PROFILE_FILES.map((file) => {
              const exists = fileByName.has(file.name);
              const active = selected === file.name;
              return (
                <Button
                  key={file.name}
                  type="button"
                  variant={active ? "secondary" : "outline"}
                  onClick={() => setSelected(file.name)}
                  className="h-auto min-w-[150px] justify-start gap-2 px-3 py-2 text-left md:min-w-0"
                >
                  <FileText className="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
                  <span className="min-w-0">
                    <span className="block truncate text-xs font-medium">
                      {file.name}
                    </span>
                    <span className="block truncate text-[11px] text-muted-foreground">
                      {exists ? "Saved" : "Not created"}
                    </span>
                  </span>
                </Button>
              );
            })}
          </div>
        </ScrollArea>

        <div className="flex min-h-[420px] flex-col gap-3">
          <div>
            <div className="flex items-center gap-2">
              <p className="text-sm font-medium">{selected}</p>
              {!current && <Badge variant="outline">Draft</Badge>}
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {PROFILE_FILES.find((f) => f.name === selected)?.description}
            </p>
          </div>
          <Tabs
            defaultValue="edit"
            className="flex min-h-[320px] flex-1 flex-col"
          >
            <TabsList className="w-fit">
              <TabsTrigger value="edit">Edit</TabsTrigger>
              <TabsTrigger value="preview">Preview</TabsTrigger>
            </TabsList>
            <TabsContent value="edit" className="mt-2 flex min-h-0 flex-1">
              <Textarea
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
                disabled={!canEdit || isLoading}
                className="min-h-[320px] flex-1 resize-none font-mono text-xs leading-5"
                spellCheck={false}
              />
            </TabsContent>
            <TabsContent value="preview" className="mt-2 min-h-0 flex-1">
              <ScrollArea className="h-[320px] rounded-md border bg-background">
                <div className="prose prose-sm max-w-none p-4 dark:prose-invert [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                  <Markdown>{draft || "_Empty profile file._"}</Markdown>
                </div>
              </ScrollArea>
            </TabsContent>
          </Tabs>
          <div className="flex items-center justify-between gap-3">
            <span className="text-xs text-muted-foreground">
              {!canEdit
                ? "You do not have permission to edit this agent."
                : dirty
                  ? "Unsaved changes"
                  : "Saved"}
            </span>
            <Button
              size="sm"
              onClick={handleSave}
              disabled={!canEdit || !dirty || saving}
            >
              {saving ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Save className="h-3.5 w-3.5" />
              )}
              Save
            </Button>
          </div>

          <div className="overflow-hidden rounded-md border bg-muted/20">
            <div className="border-b px-3 py-2">
              <p className="text-xs font-medium">Revision history</p>
            </div>
            <ScrollArea className="max-h-44">
              <div className="p-2">
                {revisions.length === 0 ? (
                  <Empty className="min-h-28 border-0 p-3">
                    <EmptyHeader>
                      <EmptyMedia variant="icon">
                        <History />
                      </EmptyMedia>
                      <EmptyTitle>No revisions yet</EmptyTitle>
                      <EmptyDescription>
                        Saving this profile file will create the first revision.
                      </EmptyDescription>
                    </EmptyHeader>
                  </Empty>
                ) : (
                  revisions.map((revision) => (
                    <div
                      key={revision.id}
                      className="rounded-md px-2 py-1.5 hover:bg-background/80"
                    >
                      <div className="flex items-center justify-between gap-3">
                        <span className="text-xs font-medium">
                          {formatDate(revision.created_at)}
                        </span>
                        <div className="flex items-center gap-2">
                          <span className="font-mono text-[11px] text-muted-foreground">
                            {revision.content.length} chars
                          </span>
                          {canEdit && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="h-6 px-2 text-[11px]"
                              disabled={saving}
                              onClick={() => handleRestore(revision.id)}
                            >
                              Restore
                            </Button>
                          )}
                        </div>
                      </div>
                      <p className="mt-1 line-clamp-2 whitespace-pre-wrap text-[11px] text-muted-foreground">
                        {revision.content || "(empty)"}
                      </p>
                    </div>
                  ))
                )}
              </div>
            </ScrollArea>
          </div>
        </div>
      </div>
    </div>
  );
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}
