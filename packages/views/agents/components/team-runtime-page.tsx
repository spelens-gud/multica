"use client";

import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
  type ReactNode,
} from "react";
import {
  AtSign,
  Camera,
  CheckCircle2,
  ChevronRight,
  Clock,
  FileText,
  Maximize2,
  Minimize2,
  Loader2,
  MessageSquare,
  Plus,
  RefreshCw,
  Save,
  Search,
  Trash2,
  Users,
  XCircle,
} from "lucide-react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@multica/core/api";
import {
  agentGroupDelegationsOptions,
  agentGroupKeys,
  agentGroupInstructionFilesOptions,
  agentGroupLinksOptions,
  agentGroupMembersOptions,
  agentGroupMessagesOptions,
  agentGroupThreadsOptions,
  agentGroupsOptions,
} from "@multica/core/agents";
import { taskMessagesOptions } from "@multica/core/chat/queries";
import { useTaskMessageStream } from "@multica/core/chat/use-task-message-stream";
import { useFileUpload } from "@multica/core/hooks/use-file-upload";
import { useWorkspaceId } from "@multica/core/hooks";
import { useModalStore } from "@multica/core/modals";
import { useWorkspacePaths } from "@multica/core/paths";
import { agentListOptions } from "@multica/core/workspace/queries";
import type {
  Agent,
  AgentDelegation,
  AgentGroup,
  AgentGroupLink,
  AgentGroupMessage,
  AgentGroupThread,
} from "@multica/core/types";
import { Badge } from "@multica/ui/components/ui/badge";
import { Button } from "@multica/ui/components/ui/button";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@multica/ui/components/ui/collapsible";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@multica/ui/components/ui/empty";
import { Input } from "@multica/ui/components/ui/input";
import { Textarea } from "@multica/ui/components/ui/textarea";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemGroup,
  ItemTitle,
} from "@multica/ui/components/ui/item";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@multica/ui/components/ui/select";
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
import { ActorAvatar as ActorAvatarBase } from "@multica/ui/components/common/actor-avatar";
import { ActorAvatar } from "../../common/actor-avatar";
import { Markdown } from "../../common/markdown";
import {
  taskMessageToTimelineItem,
  TimelineView,
} from "../../common/task-timeline-view";
import { PageHeader } from "../../layout/page-header";
import { AppLink } from "../../navigation";
import { matchesPinyin } from "../../editor/extensions/pinyin-match";

const GROUP_INSTRUCTION_FILE_NAME = "GROUP.md" as const;
const DEFAULT_GROUP_INSTRUCTIONS = `# GROUP

- 说明这个群组负责什么。
- 说明协调智能体如何拆分任务、何时委派、何时汇总。
- 说明成员之间如何回传结果和升级阻塞。`;

export function TeamRuntimePage() {
  const wsId = useWorkspaceId();
  const paths = useWorkspacePaths();
  const [search, setSearch] = useState("");
  const {
    data: groups = [],
    isLoading,
    refetch,
  } = useQuery(agentGroupsOptions(wsId));
  const { data: agents = [] } = useQuery(agentListOptions(wsId));

  const agentsById = useMemo(() => {
    const map = new Map<string, Agent>();
    for (const agent of agents) map.set(agent.id, agent);
    return map;
  }, [agents]);

  const filteredGroups = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return groups;
    return groups.filter((group) => {
      const coordinator = agentsById.get(group.coordinator_agent_id);
      return (
        group.name.toLowerCase().includes(query) ||
        matchesPinyin(group.name, query) ||
        group.description.toLowerCase().includes(query) ||
        coordinator?.name.toLowerCase().includes(query)
      );
    });
  }, [agentsById, groups, search]);

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <PageHeader className="justify-between px-5">
        <div className="flex items-center gap-2">
          <Users className="h-4 w-4 text-muted-foreground" />
          <h1 className="text-sm font-medium">群组</h1>
          {!isLoading && groups.length > 0 ? (
            <span className="text-xs tabular-nums text-muted-foreground">
              {groups.length}
            </span>
          ) : null}
        </div>
        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={() => refetch()}
          >
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => useModalStore.getState().open("create-agent-group")}
          >
            <Plus className="h-3.5 w-3.5" />
            新建群组
          </Button>
        </div>
      </PageHeader>

      <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
        {isLoading ? (
          <LoadingRow />
        ) : groups.length === 0 ? (
          <Empty className="m-6 min-h-64 border">
            <EmptyHeader>
              <EmptyMedia variant="icon">
                <Users />
              </EmptyMedia>
              <EmptyTitle>还没有群组</EmptyTitle>
              <EmptyDescription>
                创建一个群组后，可以在详情页配置协调智能体、成员和委派关系。
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <>
            <div className="flex h-12 shrink-0 items-center gap-3 border-b px-4">
              <div className="relative">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={search}
                  onChange={(event) => setSearch(event.target.value)}
                  placeholder="搜索群组..."
                  className="h-8 w-64 pl-8 text-sm"
                />
              </div>
              <span className="ml-auto font-mono text-xs tabular-nums text-muted-foreground/70">
                {filteredGroups.length} / {groups.length}
              </span>
            </div>

            {filteredGroups.length === 0 ? (
              <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                没有匹配的群组
              </div>
            ) : (
              <div className="flex-1 overflow-y-auto p-4">
                <div className="grid gap-3">
                  {filteredGroups.map((group) => (
                    <AgentGroupListCard
                      key={group.id}
                      group={group}
                      coordinator={agentsById.get(group.coordinator_agent_id)}
                      href={paths.teamDetail(group.id)}
                    />
                  ))}
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}

function AgentGroupListCard({
  group,
  coordinator,
  href,
}: {
  group: AgentGroup;
  coordinator?: Agent;
  href: string;
}) {
  const initials = group.name
    .split(/\s+/)
    .map((word) => word[0])
    .join("")
    .toUpperCase()
    .slice(0, 2);

  return (
    <AppLink
      href={href}
      className="flex items-center gap-4 rounded-lg border p-4 transition-colors hover:bg-accent/50"
    >
      <ActorAvatarBase
        name={group.name}
        initials={initials}
        avatarUrl={group.avatar_url}
        isSquad
        size={36}
      />
      <div className="min-w-0 flex-1">
        <p className="truncate font-medium">{group.name}</p>
        {group.description ? (
          <p className="mt-0.5 truncate text-sm text-muted-foreground">
            {group.description}
          </p>
        ) : null}
        <div className="mt-2 flex items-center gap-3 text-xs text-muted-foreground">
          {coordinator ? <span>协调：{coordinator.name}</span> : null}
          <span>{group.coordination_mode}</span>
        </div>
      </div>
      <ChevronRight className="h-4 w-4 shrink-0 text-muted-foreground" />
    </AppLink>
  );
}

export function TeamRuntimeDetailPage({ groupId }: { groupId: string }) {
  const wsId = useWorkspaceId();
  const paths = useWorkspacePaths();
  const qc = useQueryClient();
  const [selectedThreadId, setSelectedThreadId] = useState("");
  const [editName, setEditName] = useState("");
  const [editDescription, setEditDescription] = useState("");
  const [editCoordinatorId, setEditCoordinatorId] = useState("");
  const [memberAgentId, setMemberAgentId] = useState("");
  const [linkGroupId, setLinkGroupId] = useState("");
  const [groupInstructionContent, setGroupInstructionContent] = useState("");
  const [busy, setBusy] = useState("");

  const { data: groups = [] } = useQuery(agentGroupsOptions(wsId));
  const { data: agents = [] } = useQuery(agentListOptions(wsId));
  const selectedGroup = groups.find((g) => g.id === groupId) ?? null;
  const effectiveGroupId = selectedGroup?.id ?? groupId;
  const { data: members = [] } = useQuery(
    agentGroupMembersOptions(wsId, effectiveGroupId),
  );
  const { data: instructionFiles = [] } = useQuery(
    agentGroupInstructionFilesOptions(wsId, effectiveGroupId),
  );
  const { data: links = [] } = useQuery(
    agentGroupLinksOptions(wsId, effectiveGroupId),
  );
  const { data: threadRows = [] } = useQuery(
    agentGroupThreadsOptions(wsId, effectiveGroupId),
  );
  const threads = effectiveGroupId ? threadRows : [];
  const selectedThread = groupId
    ? (threads.find((t) => t.id === selectedThreadId) ?? threads[0] ?? null)
    : null;
  const threadId = selectedThread?.id ?? "";
  const { data: messages = [] } = useQuery(
    agentGroupMessagesOptions(wsId, threadId),
  );
  const { data: delegations = [] } = useQuery(
    agentGroupDelegationsOptions(wsId, threadId),
  );

  const memberIds = new Set(members.map((m) => m.agent_id));
  const linkedIds = new Set(links.map((l) => l.target_group_id));
  const availableAgents = agents.filter(
    (a) => !a.archived_at && !memberIds.has(a.id),
  );
  const availableLinkGroups = groups.filter(
    (g) => g.id !== groupId && g.status !== "archived" && !linkedIds.has(g.id),
  );
  const groupInstructionFile =
    instructionFiles.find(
      (file) => file.file_name === GROUP_INSTRUCTION_FILE_NAME,
    ) ?? null;
  useEffect(() => {
    setEditName(selectedGroup?.name ?? "");
    setEditDescription(selectedGroup?.description ?? "");
    setEditCoordinatorId(selectedGroup?.coordinator_agent_id ?? "");
  }, [
    selectedGroup?.id,
    selectedGroup?.name,
    selectedGroup?.description,
    selectedGroup?.coordinator_agent_id,
  ]);
  useEffect(() => {
    setGroupInstructionContent(
      groupInstructionFile?.content ?? DEFAULT_GROUP_INSTRUCTIONS,
    );
  }, [effectiveGroupId, groupInstructionFile?.content]);

  const addMember = async () => {
    if (!selectedGroup || !memberAgentId) return;
    setBusy("member");
    try {
      await api.upsertAgentGroupMember(wsId, selectedGroup.id, {
        agent_id: memberAgentId,
        role: "member",
      });
      setMemberAgentId("");
      await qc.invalidateQueries({
        queryKey: agentGroupKeys.members(wsId, selectedGroup.id),
      });
      toast.success("Member added");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to add member");
    } finally {
      setBusy("");
    }
  };

  const updateGroup = async () => {
    if (!selectedGroup || !editName.trim() || !editCoordinatorId) return;
    setBusy("update-group");
    try {
      await api.updateAgentGroup(wsId, selectedGroup.id, {
        name: editName.trim(),
        description: editDescription,
        coordinator_agent_id: editCoordinatorId,
      });
      await qc.invalidateQueries({ queryKey: agentGroupKeys.list(wsId) });
      toast.success("Team updated");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to update team");
    } finally {
      setBusy("");
    }
  };

  const updateGroupAvatar = async (avatarUrl: string) => {
    if (!selectedGroup) return;
    await api.updateAgentGroup(wsId, selectedGroup.id, {
      avatar_url: avatarUrl,
    });
    await qc.invalidateQueries({ queryKey: agentGroupKeys.list(wsId) });
  };

  const saveGroupInstructions = async () => {
    if (!selectedGroup) return;
    setBusy("group-instructions");
    try {
      await api.upsertAgentGroupInstructionFile(
        wsId,
        selectedGroup.id,
        GROUP_INSTRUCTION_FILE_NAME,
        {
          content: groupInstructionContent,
          metadata: { source: "team-runtime-detail" },
        },
      );
      await qc.invalidateQueries({
        queryKey: agentGroupKeys.instructionFiles(wsId, selectedGroup.id),
      });
      toast.success("群组指令已保存");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "保存群组指令失败");
    } finally {
      setBusy("");
    }
  };

  const deleteGroup = async () => {
    if (!selectedGroup) return;
    const deletedGroupId = selectedGroup.id;
    setBusy("delete-group");
    try {
      await api.archiveAgentGroup(wsId, deletedGroupId);
      setSelectedThreadId("");
      await Promise.all([
        qc.invalidateQueries({ queryKey: agentGroupKeys.list(wsId) }),
        qc.invalidateQueries({
          queryKey: agentGroupKeys.threads(wsId, deletedGroupId),
        }),
      ]);
      qc.removeQueries({ queryKey: agentGroupKeys.threads(wsId, "") });
      toast.success("Team deleted");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to delete team");
    } finally {
      setBusy("");
    }
  };

  const deleteThread = async (threadIdToDelete: string) => {
    if (!selectedGroup) return;
    setBusy(`thread-${threadIdToDelete}`);
    try {
      await api.deleteAgentGroupThread(wsId, threadIdToDelete);
      if (selectedThreadId === threadIdToDelete) {
        setSelectedThreadId("");
      }
      await Promise.all([
        qc.invalidateQueries({
          queryKey: agentGroupKeys.threads(wsId, selectedGroup.id),
        }),
        qc.invalidateQueries({
          queryKey: agentGroupKeys.messages(wsId, threadIdToDelete),
        }),
        qc.invalidateQueries({
          queryKey: agentGroupKeys.delegations(wsId, threadIdToDelete),
        }),
      ]);
      toast.success("Thread deleted");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to delete thread");
    } finally {
      setBusy("");
    }
  };

  const removeMember = async (agentId: string) => {
    if (!selectedGroup) return;
    setBusy(`member-${agentId}`);
    try {
      await api.deleteAgentGroupMember(wsId, selectedGroup.id, agentId);
      await qc.invalidateQueries({
        queryKey: agentGroupKeys.members(wsId, selectedGroup.id),
      });
      toast.success("Member removed");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to remove member");
    } finally {
      setBusy("");
    }
  };

  const addLink = async () => {
    if (!selectedGroup || !linkGroupId) return;
    setBusy("link");
    try {
      await api.upsertAgentGroupLink(wsId, selectedGroup.id, {
        target_group_id: linkGroupId,
        link_type: "delegate",
        status: "active",
      });
      setLinkGroupId("");
      await qc.invalidateQueries({
        queryKey: agentGroupKeys.links(wsId, selectedGroup.id),
      });
      toast.success("Delegation link added");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to add link");
    } finally {
      setBusy("");
    }
  };

  const removeLink = async (targetGroupId: string) => {
    if (!selectedGroup) return;
    setBusy(`link-${targetGroupId}`);
    try {
      await api.deleteAgentGroupLink(wsId, selectedGroup.id, targetGroupId);
      await qc.invalidateQueries({
        queryKey: agentGroupKeys.links(wsId, selectedGroup.id),
      });
      toast.success("Delegation link removed");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to remove link");
    } finally {
      setBusy("");
    }
  };

  const cancelDelegation = async (delegationId: string) => {
    if (!selectedThread) return;
    setBusy(`delegation-${delegationId}`);
    try {
      await api.cancelAgentDelegation(wsId, delegationId, {
        result: { reason: "cancelled" },
      });
      await Promise.all([
        qc.invalidateQueries({
          queryKey: agentGroupKeys.delegations(wsId, selectedThread.id),
        }),
        qc.invalidateQueries({
          queryKey: agentGroupKeys.messages(wsId, selectedThread.id),
        }),
      ]);
      toast.success("Delegation cancelled");
    } catch (e) {
      toast.error(
        e instanceof Error ? e.message : "Failed to cancel delegation",
      );
    } finally {
      setBusy("");
    }
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <PageHeader className="justify-between px-5">
        <div className="flex items-center gap-2">
          <AppLink
            href={paths.teams()}
            className="text-sm text-muted-foreground hover:text-foreground"
          >
            群组
          </AppLink>
          <ChevronRight className="h-3.5 w-3.5 text-muted-foreground" />
          <h1 className="text-sm font-semibold">
            {selectedGroup?.name ?? "群组详情"}
          </h1>
        </div>
      </PageHeader>
      <div className="min-h-0 flex-1 overflow-y-auto p-4 md:p-6">
        <main className="grid min-h-0 min-w-0 gap-4 overflow-y-auto xl:grid-cols-[minmax(420px,1fr)_minmax(360px,420px)] xl:overflow-hidden">
          <section className="flex min-h-0 min-w-0 flex-col gap-4 xl:overflow-y-auto">
            {selectedGroup ? (
              <>
                <GroupCard
                  group={selectedGroup}
                  editName={editName}
                  editDescription={editDescription}
                  editCoordinatorId={editCoordinatorId}
                  members={members}
                  agents={agents}
                  links={links}
                  groups={groups}
                  availableAgents={availableAgents}
                  availableLinkGroups={availableLinkGroups}
                  memberAgentId={memberAgentId}
                  linkGroupId={linkGroupId}
                  onEditNameChange={setEditName}
                  onEditDescriptionChange={setEditDescription}
                  onEditCoordinatorIdChange={setEditCoordinatorId}
                  onUpdateGroup={updateGroup}
                  onUploadAvatar={updateGroupAvatar}
                  onDeleteGroup={deleteGroup}
                  onMemberAgentIdChange={setMemberAgentId}
                  onLinkGroupIdChange={setLinkGroupId}
                  onAddMember={addMember}
                  onRemoveMember={removeMember}
                  onAddLink={addLink}
                  onRemoveLink={removeLink}
                  busy={busy}
                />
                <GroupInstructionFileCard
                  content={groupInstructionContent}
                  savedAt={groupInstructionFile?.updated_at ?? null}
                  busy={busy === "group-instructions"}
                  onContentChange={setGroupInstructionContent}
                  onSave={saveGroupInstructions}
                />
                <ThreadList
                  threads={threads}
                  selectedThreadId={threadId}
                  onSelect={setSelectedThreadId}
                  onDelete={deleteThread}
                  busy={busy}
                />
              </>
            ) : (
              <Empty className="h-64 border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Users />
                  </EmptyMedia>
                  <EmptyTitle>Create an agent group to start</EmptyTitle>
                  <EmptyDescription>
                    Groups can coordinate members, delegate to other groups, and
                    keep private runtime threads.
                  </EmptyDescription>
                </EmptyHeader>
              </Empty>
            )}
          </section>

          <ThreadDetail
            thread={selectedThread}
            messages={messages}
            delegations={delegations}
            groups={groups}
            agents={agents}
            links={links}
            selectedGroup={selectedGroup}
            busy={busy}
            onCancelDelegation={cancelDelegation}
          />
        </main>
      </div>
    </div>
  );
}

function LoadingRow() {
  return (
    <div className="flex items-center p-3 text-sm text-muted-foreground">
      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
      Loading...
    </div>
  );
}

function GroupInstructionFileCard({
  content,
  savedAt,
  busy,
  onContentChange,
  onSave,
}: {
  content: string;
  savedAt: string | null;
  busy: boolean;
  onContentChange: (content: string) => void;
  onSave: () => void;
}) {
  const preview = content.trim();
  return (
    <div className="rounded-md border bg-background">
      <div className="flex items-center justify-between gap-3 border-b px-3 py-2">
        <div className="flex min-w-0 items-center gap-2">
          <FileText className="h-4 w-4 shrink-0 text-muted-foreground" />
          <p className="truncate text-sm font-medium">GROUP.md</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          {savedAt ? (
            <span className="hidden text-xs text-muted-foreground sm:inline">
              已保存 {new Date(savedAt).toLocaleString()}
            </span>
          ) : null}
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={onSave}
            disabled={busy}
          >
            {busy ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <Save className="h-3.5 w-3.5" />
            )}
            保存
          </Button>
        </div>
      </div>
      <Tabs defaultValue="edit" className="p-3">
        <TabsList className="w-fit">
          <TabsTrigger value="edit">Edit</TabsTrigger>
          <TabsTrigger value="preview">Preview</TabsTrigger>
        </TabsList>
        <TabsContent value="edit" className="mt-3">
          <Textarea
            value={content}
            onChange={(event) => onContentChange(event.target.value)}
            className="min-h-56 resize-y font-mono text-xs leading-5"
            spellCheck={false}
          />
        </TabsContent>
        <TabsContent value="preview" className="mt-3">
          <div className="min-h-56 rounded-md border bg-muted/20 p-3">
            {preview ? (
              <div className="text-sm">
                <Markdown>{preview}</Markdown>
              </div>
            ) : (
              <p className="text-sm text-muted-foreground">暂无内容</p>
            )}
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}

function AgentGroupAvatarEditor({
  group,
  uploading,
  onUpload,
}: {
  group: AgentGroup;
  uploading: boolean;
  onUpload: (url: string) => Promise<void>;
}) {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const { upload, uploading: fileUploading } = useFileUpload(api);
  const busy = uploading || fileUploading;
  const initials = group.name
    .split(/\s+/)
    .map((word) => word[0])
    .join("")
    .toUpperCase()
    .slice(0, 2);

  const handleFile = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    event.target.value = "";
    try {
      const result = await upload(file);
      if (!result) return;
      await onUpload(result.link);
      toast.success("群组头像已更新");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "上传群组头像失败");
    }
  };

  return (
    <>
      <button
        type="button"
        className="group relative h-16 w-16 shrink-0 overflow-hidden rounded-lg bg-muted focus:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        onClick={() => fileInputRef.current?.click()}
        disabled={busy}
        aria-label="更换群组头像"
      >
        <ActorAvatarBase
          name={group.name}
          initials={initials}
          avatarUrl={group.avatar_url}
          isSquad
          size={64}
          className="rounded-none"
        />
        <div className="absolute inset-0 flex items-center justify-center bg-black/40 opacity-0 transition-opacity group-hover:opacity-100">
          {busy ? (
            <Loader2 className="h-4 w-4 animate-spin text-white" />
          ) : (
            <Camera className="h-4 w-4 text-white" />
          )}
        </div>
      </button>
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        className="hidden"
        onChange={handleFile}
      />
    </>
  );
}

function GroupCard(props: {
  group: AgentGroup;
  editName: string;
  editDescription: string;
  editCoordinatorId: string;
  members: any[];
  agents: any[];
  links: any[];
  groups: any[];
  availableAgents: any[];
  availableLinkGroups: any[];
  memberAgentId: string;
  linkGroupId: string;
  onEditNameChange: (name: string) => void;
  onEditDescriptionChange: (description: string) => void;
  onEditCoordinatorIdChange: (id: string) => void;
  onUpdateGroup: () => void;
  onUploadAvatar: (url: string) => Promise<void>;
  onDeleteGroup: () => void;
  onMemberAgentIdChange: (id: string) => void;
  onLinkGroupIdChange: (id: string) => void;
  onAddMember: () => void;
  onRemoveMember: (id: string) => void;
  onAddLink: () => void;
  onRemoveLink: (id: string) => void;
  busy: string;
}) {
  const selectedEditCoordinatorName =
    props.agents.find((a) => a.id === props.editCoordinatorId)?.name ?? "";
  const selectedMemberName =
    props.availableAgents.find((a) => a.id === props.memberAgentId)?.name ?? "";
  const selectedLinkName =
    props.availableLinkGroups.find((g) => g.id === props.linkGroupId)?.name ??
    "";
  const isDirty =
    props.editName.trim() !== props.group.name ||
    props.editDescription !== props.group.description ||
    props.editCoordinatorId !== props.group.coordinator_agent_id;
  return (
    <div className="rounded-md border bg-background p-3">
      <div className="flex items-start gap-3">
        <AgentGroupAvatarEditor
          group={props.group}
          uploading={props.busy === "avatar"}
          onUpload={props.onUploadAvatar}
        />
        <div className="min-w-0 flex-1 space-y-2">
          <div className="grid gap-2 xl:grid-cols-[minmax(0,1fr)_220px_auto_auto]">
            <Input
              value={props.editName}
              onChange={(e) => props.onEditNameChange(e.target.value)}
              className="h-8 min-w-0"
              placeholder="群组名称"
            />
            <Select
              value={props.editCoordinatorId}
              onValueChange={(value) =>
                value && props.onEditCoordinatorIdChange(value)
              }
            >
              <SelectTrigger className="min-w-0" size="sm">
                <SelectValue placeholder="Coordinator...">
                  {selectedEditCoordinatorName || undefined}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {props.agents
                  .filter((a) => !a.archived_at)
                  .map((a) => (
                    <SelectItem key={a.id} value={a.id}>
                      {a.name}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={props.onUpdateGroup}
              disabled={
                !props.editName.trim() ||
                !props.editCoordinatorId ||
                !isDirty ||
                props.busy === "update-group"
              }
            >
              {props.busy === "update-group" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Save className="h-3.5 w-3.5" />
              )}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={props.onDeleteGroup}
              disabled={props.busy === "delete-group"}
            >
              {props.busy === "delete-group" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Trash2 className="h-3.5 w-3.5" />
              )}
            </Button>
          </div>
          <Textarea
            value={props.editDescription}
            onChange={(event) =>
              props.onEditDescriptionChange(event.target.value)
            }
            className="min-h-16 resize-y text-sm"
            placeholder="这个群组负责什么..."
          />
        </div>
      </div>
      <div className="mt-3 flex flex-wrap gap-2">
        {props.members.map((m) => {
          const agent = props.agents.find((a) => a.id === m.agent_id);
          return (
            <Badge key={m.id} variant="outline" className="gap-1">
              {agent?.name ?? m.agent_id.slice(0, 8)} · {m.role}
              {m.role !== "coordinator" ? (
                <button
                  type="button"
                  onClick={() => props.onRemoveMember(m.agent_id)}
                  disabled={props.busy === `member-${m.agent_id}`}
                >
                  {props.busy === `member-${m.agent_id}` ? (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  ) : (
                    <Trash2 className="h-3 w-3" />
                  )}
                </button>
              ) : null}
            </Badge>
          );
        })}
      </div>
      <div className="mt-3 grid gap-2 xl:grid-cols-2">
        <div className="flex gap-2">
          <Select
            value={props.memberAgentId}
            onValueChange={(value) =>
              value && props.onMemberAgentIdChange(value)
            }
          >
            <SelectTrigger className="min-w-0 flex-1" size="sm">
              <SelectValue placeholder="Add member...">
                {selectedMemberName || undefined}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              {props.availableAgents.map((a) => (
                <SelectItem key={a.id} value={a.id}>
                  {a.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={props.onAddMember}
            disabled={!props.memberAgentId || props.busy === "member"}
          >
            <Plus className="h-3.5 w-3.5" />
          </Button>
        </div>
        <div className="flex gap-2">
          <Select
            value={props.linkGroupId}
            onValueChange={(value) => value && props.onLinkGroupIdChange(value)}
          >
            <SelectTrigger className="min-w-0 flex-1" size="sm">
              <SelectValue placeholder="Allow delegate to...">
                {selectedLinkName || undefined}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              {props.availableLinkGroups.map((g) => (
                <SelectItem key={g.id} value={g.id}>
                  {g.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={props.onAddLink}
            disabled={!props.linkGroupId || props.busy === "link"}
          >
            <Plus className="h-3.5 w-3.5" />
          </Button>
        </div>
      </div>
      <div className="mt-3 flex flex-wrap gap-2">
        {props.links.map((l) => {
          const target = props.groups.find((g) => g.id === l.target_group_id);
          return (
            <Badge key={l.id} variant="secondary" className="gap-1">
              delegates to {target?.name ?? l.target_group_id.slice(0, 8)}
              <button
                type="button"
                onClick={() => props.onRemoveLink(l.target_group_id)}
                disabled={props.busy === `link-${l.target_group_id}`}
              >
                {props.busy === `link-${l.target_group_id}` ? (
                  <Loader2 className="h-3 w-3 animate-spin" />
                ) : (
                  <Trash2 className="h-3 w-3" />
                )}
              </button>
            </Badge>
          );
        })}
      </div>
    </div>
  );
}

function ThreadList({
  threads,
  selectedThreadId,
  onSelect,
  onDelete,
  busy,
}: {
  threads: AgentGroupThread[];
  selectedThreadId: string;
  onSelect: (id: string) => void;
  onDelete: (id: string) => void;
  busy: string;
}) {
  return (
    <div className="min-w-0 rounded-md border bg-background">
      {threads.length === 0 ? (
        <Empty className="min-h-40 border-0">
          <EmptyHeader>
            <EmptyTitle>No threads yet</EmptyTitle>
            <EmptyDescription>
              Team conversations assigned to this group will appear here.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <ItemGroup className="gap-0.5 p-1" data-size="sm">
          {threads.map((thread) => (
            <Item
              key={thread.id}
              variant={selectedThreadId === thread.id ? "muted" : "default"}
              size="sm"
              className="items-center px-3 py-1.5"
              render={
                <button type="button" onClick={() => onSelect(thread.id)} />
              }
            >
              <ItemContent className="min-w-0">
                <ItemTitle className="max-w-full truncate">
                  {thread.title || thread.objective}
                </ItemTitle>
              </ItemContent>
              <ItemActions className="shrink-0">
                <RuntimeStatusLabel status={thread.status} />
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="h-7 w-7 shrink-0 text-muted-foreground"
                  onClick={(e) => {
                    e.stopPropagation();
                    onDelete(thread.id);
                  }}
                  disabled={busy === `thread-${thread.id}`}
                >
                  {busy === `thread-${thread.id}` ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Trash2 className="h-3.5 w-3.5" />
                  )}
                </Button>
              </ItemActions>
            </Item>
          ))}
        </ItemGroup>
      )}
    </div>
  );
}

function ThreadDetail(props: {
  thread: AgentGroupThread | null;
  messages: AgentGroupMessage[];
  delegations: AgentDelegation[];
  groups: AgentGroup[];
  agents: Agent[];
  links: AgentGroupLink[];
  selectedGroup: AgentGroup | null;
  busy: string;
  onCancelDelegation: (delegationId: string) => void;
}) {
  const [isFullscreen, setIsFullscreen] = useState(false);
  if (!props.thread) {
    return (
      <aside className="rounded-md border bg-background p-4 text-sm text-muted-foreground">
        Select a thread.
      </aside>
    );
  }

  const coordinator = props.agents.find(
    (a) => a.id === props.selectedGroup?.coordinator_agent_id,
  );
  const allowedTargets = props.links
    .filter(
      (l) =>
        l.status === "active" &&
        (l.link_type === "delegate" || l.link_type === "both"),
    )
    .map((l) => props.groups.find((g) => g.id === l.target_group_id))
    .filter((g): g is AgentGroup => !!g && g.status !== "archived");
  const items = buildConversationItems(props.messages, props.delegations);
  const threadTaskId = resolveThreadTaskID(props.thread);
  const isThreadRunning = props.thread.status === "running";
  const shouldShowLiveTask =
    isUUIDLike(threadTaskId) &&
    (isThreadRunning ||
      !hasPersistedTaskBackedMessage(props.messages, threadTaskId));

  return (
    <aside
      className={
        isFullscreen
          ? "absolute inset-3 z-50 flex min-h-0 min-w-0 flex-col overflow-hidden rounded-xl border bg-background shadow-2xl"
          : "flex min-h-[420px] min-w-0 flex-col rounded-md border bg-background xl:min-h-0"
      }
    >
      <div className="border-b p-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">
              {props.thread.title || "Thread detail"}
            </p>
            <p className="mt-1 line-clamp-2 text-xs text-muted-foreground">
              {props.thread.objective}
            </p>
          </div>
          <div className="flex shrink-0 items-center gap-1">
            <RuntimeStatusLabel status={props.thread.status} />
            <Button
              type="button"
              size="icon"
              variant="ghost"
              className="h-7 w-7 text-muted-foreground"
              onClick={() => setIsFullscreen((v) => !v)}
              aria-label={isFullscreen ? "Exit fullscreen" : "Open fullscreen"}
            >
              {isFullscreen ? (
                <Minimize2 className="h-3.5 w-3.5" />
              ) : (
                <Maximize2 className="h-3.5 w-3.5" />
              )}
            </Button>
          </div>
        </div>
        <div className="mt-3 flex flex-wrap gap-1.5 text-xs text-muted-foreground">
          {coordinator ? (
            <Badge variant="outline" className="max-w-full gap-1">
              <Users className="h-3 w-3 shrink-0" />
              <span className="truncate">{coordinator.name}</span>
              <span className="shrink-0">coordinator</span>
            </Badge>
          ) : null}
          {allowedTargets.map((group) => (
            <Badge
              key={group.id}
              variant="outline"
              className="max-w-full gap-1"
            >
              <AtSign className="h-3 w-3 shrink-0" />
              <span className="truncate">{group.name}</span>
            </Badge>
          ))}
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        <div
          className={
            isFullscreen ? "mx-auto w-full max-w-4xl space-y-3" : "space-y-3"
          }
        >
          {items.length === 0 ? (
            <Empty className="h-full min-h-64 border-0">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <MessageSquare />
                </EmptyMedia>
                <EmptyTitle>No conversation yet</EmptyTitle>
              </EmptyHeader>
            </Empty>
          ) : (
            items.map((item) =>
              item.kind === "message" ? (
                <ConversationMessage
                  key={item.id}
                  message={item.message}
                  agents={props.agents}
                  groups={props.groups}
                  selectedGroup={props.selectedGroup}
                  fallbackTaskId={threadTaskId}
                />
              ) : (
                <DelegationEvent
                  key={item.id}
                  delegation={item.delegation}
                  agents={props.agents}
                  groups={props.groups}
                  busy={props.busy}
                  onCancelDelegation={props.onCancelDelegation}
                />
              ),
            )
          )}
          {shouldShowLiveTask ? (
            <LiveThreadTaskMessage
              taskId={threadTaskId}
              actor={coordinator?.name ?? props.selectedGroup?.name ?? "Agent"}
              actorAgentId={coordinator?.id ?? ""}
              running={isThreadRunning}
            />
          ) : null}
        </div>
      </div>

      <div className="border-t bg-muted/20 px-4 py-2 text-xs text-muted-foreground">
        {items.length} events
      </div>
    </aside>
  );
}

type ConversationItem =
  | { id: string; kind: "message"; at: string; message: AgentGroupMessage }
  | { id: string; kind: "delegation"; at: string; delegation: AgentDelegation };

function buildConversationItems(
  messages: AgentGroupMessage[],
  delegations: AgentDelegation[],
): ConversationItem[] {
  const visibleMessages = dedupeGroupMessages(messages);
  return [
    ...visibleMessages.map((message) => ({
      id: `message-${message.id}`,
      kind: "message" as const,
      at: message.created_at,
      message,
    })),
    ...delegations.map((delegation) => ({
      id: `delegation-${delegation.id}`,
      kind: "delegation" as const,
      at: delegation.created_at,
      delegation,
    })),
  ].sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime());
}

function dedupeGroupMessages(messages: AgentGroupMessage[]) {
  const seen = new Set<string>();
  return messages.filter((message) => {
    if (
      message.provenance?.source !== "agent_session_message" ||
      message.message_type !== "result"
    ) {
      return true;
    }
    const sourceTaskID =
      typeof message.provenance.source_task_id === "string"
        ? message.provenance.source_task_id
        : "";
    const key = [
      message.source_agent_id ?? "",
      sourceTaskID,
      message.message_type,
    ].join(":");
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function ConversationMessage(props: {
  message: AgentGroupMessage;
  agents: Agent[];
  groups: AgentGroup[];
  selectedGroup: AgentGroup | null;
  fallbackTaskId?: string;
}) {
  const spawnTarget = resolveSpawnTarget(props.message, props.agents);
  const actor = resolveMessageActor(
    props.message,
    props.agents,
    props.groups,
    props.selectedGroup,
  );
  const actorAgentID = resolveMessageAgentID(
    props.message,
    props.selectedGroup,
  );
  const taskId =
    resolveMessageTaskID(props.message) ||
    (props.message.message_type === "request" ? props.fallbackTaskId : "") ||
    "";
  const shouldRenderTaskTimeline = props.message.message_type !== "request";
  const isSummary = isSummaryMessage(props.message);
  const isMember = props.message.source_type === "member";
  const isResult = props.message.message_type === "result" && !isSummary;
  const replyTarget = isResult
    ? extractLeadingAgentMention(props.message.content, props.agents)
    : null;
  const displayContent = replyTarget?.content ?? props.message.content;
  if (spawnTarget) {
    return (
      <div className="flex items-start gap-2">
        {actorAgentID ? (
          <ActorAvatar
            actorType="agent"
            actorId={actorAgentID}
            size={24}
            enableHoverCard
          />
        ) : null}
        <div className="max-w-[88%] rounded-md border border-sky-200 bg-sky-50 px-3 py-2 text-sky-950">
          <div className="mb-1 flex flex-wrap items-center gap-1.5 text-[11px] text-sky-700">
            <span className="font-medium">{actor}</span>
            <span>·</span>
            <span>委派</span>
            <span>·</span>
            <span>{formatConversationTime(props.message.created_at)}</span>
          </div>
          <div className="flex flex-wrap items-center gap-1.5 text-sm font-medium">
            <span>委派给</span>
            <Badge
              variant="outline"
              className="max-w-full gap-1 border-sky-300 bg-background/80 text-sky-900"
            >
              <AtSign className="h-3 w-3 shrink-0" />
              <span className="truncate">{spawnTarget.name}</span>
            </Badge>
          </div>
          <CollapsibleMessageText
            className="mt-2"
            maxLength={220}
            textForLength={spawnTarget.prompt}
          >
            {renderMessageMarkdown(
              spawnTarget.prompt,
              props.agents,
              props.groups,
            )}
          </CollapsibleMessageText>
          {shouldRenderTaskTimeline ? (
            <GroupMessageTaskTimeline
              taskId={taskId}
              displayedContent={spawnTarget.prompt}
            />
          ) : null}
        </div>
      </div>
    );
  }
  return (
    <div
      className={`flex items-start gap-2 ${isMember ? "justify-end" : "justify-start"}`}
    >
      {!isMember && actorAgentID ? (
        <ActorAvatar
          actorType="agent"
          actorId={actorAgentID}
          size={24}
          enableHoverCard
        />
      ) : null}
      <div
        className={`max-w-[88%] rounded-md border px-3 py-2 ${
          isMember
            ? "border-primary/20 bg-primary text-primary-foreground"
            : isSummary
              ? "border-violet-200 bg-violet-50 text-violet-950"
              : isResult
                ? "border-emerald-200 bg-emerald-50 text-emerald-950"
                : "bg-muted/30"
        }`}
      >
        <div
          className={`mb-1 flex items-center gap-1.5 text-[11px] ${
            isMember ? "text-primary-foreground/80" : "text-muted-foreground"
          }`}
        >
          <span className="font-medium">{actor}</span>
          <span>·</span>
          <span>{messageTypeLabel(props.message)}</span>
          <span>·</span>
          <span>{formatConversationTime(props.message.created_at)}</span>
        </div>
        {replyTarget ? (
          <div className="mb-2 flex flex-wrap items-center gap-1.5 text-sm font-medium">
            <span>回复给</span>
            <Badge
              variant="outline"
              className="max-w-full gap-1 border-emerald-300 bg-background/80 text-emerald-900"
            >
              <AtSign className="h-3 w-3 shrink-0" />
              <span className="truncate">{replyTarget.agent.name}</span>
            </Badge>
          </div>
        ) : null}
        <CollapsibleMessageText
          maxLength={360}
          textForLength={displayContent}
          contentClassName={isMember ? "prose-invert" : undefined}
        >
          {renderMessageMarkdown(displayContent, props.agents, props.groups)}
        </CollapsibleMessageText>
        {shouldRenderTaskTimeline ? (
          <GroupMessageTaskTimeline
            taskId={taskId}
            displayedContent={displayContent}
          />
        ) : null}
      </div>
      {isMember && actorAgentID ? (
        <ActorAvatar
          actorType="agent"
          actorId={actorAgentID}
          size={24}
          enableHoverCard
        />
      ) : null}
    </div>
  );
}

function LiveThreadTaskMessage({
  taskId,
  actor,
  actorAgentId,
  running,
}: {
  taskId: string;
  actor: string;
  actorAgentId: string;
  running: boolean;
}) {
  useTaskMessageStream(taskId, { enabled: isUUIDLike(taskId) });
  const { data: taskMessages } = useQuery({
    ...taskMessagesOptions(taskId),
    enabled: isUUIDLike(taskId),
  });
  const timeline = (taskMessages ?? []).map(taskMessageToTimelineItem);
  if (timeline.length === 0) return null;

  return (
    <div className="flex items-start justify-start gap-2">
      {actorAgentId ? (
        <ActorAvatar
          actorType="agent"
          actorId={actorAgentId}
          size={24}
          enableHoverCard
        />
      ) : null}
      <div className="max-w-[88%] rounded-md border bg-muted/30 px-3 py-2">
        <div className="mb-2 flex items-center gap-1.5 text-[11px] text-muted-foreground">
          <span className="font-medium">{actor}</span>
          <span>·</span>
          <span>{running ? "运行中" : "执行记录"}</span>
          {running ? (
            <>
              <span>·</span>
              <Loader2 className="h-3 w-3 animate-spin" />
            </>
          ) : null}
        </div>
        <TimelineView items={timeline} defaultToolsOpen={running} />
      </div>
    </div>
  );
}

function GroupMessageTaskTimeline({
  taskId,
  displayedContent,
}: {
  taskId: string;
  displayedContent: string;
}) {
  useTaskMessageStream(taskId, { enabled: isUUIDLike(taskId) });
  const { data: taskMessages } = useQuery({
    ...taskMessagesOptions(taskId),
    enabled: isUUIDLike(taskId),
  });
  const timeline = (taskMessages ?? [])
    .map(taskMessageToTimelineItem)
    .filter((item) => !isDuplicateFinalText(item, displayedContent));
  if (timeline.length === 0) return null;
  const toolCount = timeline.filter((item) => item.type === "tool_use").length;
  return (
    <div className="mt-3 space-y-2 border-t border-current/10 pt-2">
      <Collapsible defaultOpen={false}>
        <CollapsibleTrigger className="flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground transition-colors">
          <ChevronRight className="size-3" />
          <span>思考与工具调用</span>
          {toolCount > 0 ? <span>· {toolCount} tools</span> : null}
        </CollapsibleTrigger>
        <CollapsibleContent className="mt-1">
          <TimelineView items={timeline} defaultToolsOpen={false} />
        </CollapsibleContent>
      </Collapsible>
    </div>
  );
}

function isDuplicateFinalText(
  item: ReturnType<typeof taskMessageToTimelineItem>,
  displayedContent: string,
) {
  if (item.type !== "text") return false;
  const itemText = normalizeComparableText(item.content ?? "");
  const displayedText = normalizeComparableText(displayedContent);
  if (!itemText || !displayedText) return false;
  return itemText === displayedText || displayedText.includes(itemText);
}

function normalizeComparableText(value: string) {
  return value.replace(/\s+/g, " ").trim();
}

function isUUIDLike(value: string) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
    value,
  );
}

function CollapsibleMessageText({
  children,
  className,
  contentClassName,
  maxLength,
  textForLength,
}: {
  children: ReactNode;
  className?: string;
  contentClassName?: string;
  maxLength: number;
  textForLength?: string;
}) {
  const text = textForLength ?? (typeof children === "string" ? children : "");
  const shouldCollapse = text.length > maxLength;
  const [expanded, setExpanded] = useState(false);
  return (
    <div className={className}>
      <div
        className={`prose prose-sm max-w-none break-words text-sm leading-relaxed dark:prose-invert [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 ${contentClassName ?? ""} ${
          shouldCollapse && !expanded ? "line-clamp-5" : ""
        }`}
      >
        {children}
      </div>
      {shouldCollapse ? (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="mt-1 h-6 px-1 text-xs text-muted-foreground"
          onClick={() => setExpanded((v) => !v)}
        >
          {expanded ? "收起" : "展开全部"}
        </Button>
      ) : null}
    </div>
  );
}

function resolveSpawnTarget(message: AgentGroupMessage, agents: Agent[]) {
  if (
    message.provenance?.source !== "agent_session_spawn" ||
    message.provenance?.action !== "spawn"
  ) {
    return null;
  }
  const payload = message.payload;
  const targetID =
    typeof payload.target_agent_id === "string" ? payload.target_agent_id : "";
  const payloadName =
    typeof payload.target_agent_name === "string"
      ? payload.target_agent_name
      : "";
  const agent = agents.find((a) => a.id === targetID);
  const name = agent?.name || payloadName || targetID || "unknown agent";
  const prompt =
    typeof payload.prompt === "string" && payload.prompt.trim() !== ""
      ? payload.prompt
      : message.content;
  return { id: targetID, name, prompt };
}

function resolveMessageTaskID(message: AgentGroupMessage) {
  const provenance = message.provenance ?? {};
  for (const key of ["source_task_id", "task_id", "target_task_id"]) {
    const value = provenance[key];
    if (typeof value === "string" && value.trim() !== "") return value;
  }
  const payloadTaskID = message.payload?.task_id;
  return typeof payloadTaskID === "string" ? payloadTaskID : "";
}

function resolveThreadTaskID(thread: AgentGroupThread) {
  const taskID = thread.metadata?.task_id;
  return typeof taskID === "string" ? taskID : "";
}

function hasPersistedTaskBackedMessage(
  messages: AgentGroupMessage[],
  taskId: string,
) {
  return messages.some((message) => {
    if (message.message_type === "request") return false;
    return resolveMessageTaskID(message) === taskId;
  });
}

function DelegationEvent(props: {
  delegation: AgentDelegation;
  agents: Agent[];
  groups: AgentGroup[];
  busy: string;
  onCancelDelegation: (delegationId: string) => void;
}) {
  const targetGroup = props.groups.find(
    (g) => g.id === props.delegation.target_group_id,
  );
  const coordinator = props.agents.find(
    (a) => a.id === props.delegation.coordinator_agent_id,
  );
  const canCancel =
    props.delegation.status === "queued" ||
    props.delegation.status === "running";
  return (
    <div className="rounded-md border border-dashed bg-muted/20 p-3">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-1.5 text-xs">
            <StatusIcon status={props.delegation.status} />
            <span className="font-medium">委托任务</span>
            <span className="text-muted-foreground">给</span>
            <Badge variant="outline" className="max-w-full gap-1">
              <AtSign className="h-3 w-3 shrink-0" />
              <span className="truncate">
                {targetGroup?.name ??
                  props.delegation.target_group_id?.slice(0, 8) ??
                  "unknown"}
              </span>
            </Badge>
          </div>
          <p className="mt-1 text-[11px] text-muted-foreground">
            {coordinator ? `${coordinator.name} 接收` : "等待目标 coordinator"}{" "}
            · {formatConversationTime(props.delegation.created_at)}
          </p>
        </div>
        <RuntimeStatusLabel status={props.delegation.status} />
      </div>
      <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed">
        {props.delegation.prompt}
      </p>
      {canCancel ? (
        <Button
          type="button"
          size="sm"
          variant="ghost"
          className="mt-2 h-7 px-2 text-xs"
          onClick={() => props.onCancelDelegation(props.delegation.id)}
          disabled={props.busy === `delegation-${props.delegation.id}`}
        >
          {props.busy === `delegation-${props.delegation.id}` ? (
            <Loader2 className="h-3 w-3 animate-spin" />
          ) : (
            "Cancel delegation"
          )}
        </Button>
      ) : null}
    </div>
  );
}

function resolveMessageActor(
  message: AgentGroupMessage,
  agents: Agent[],
  groups: AgentGroup[],
  selectedGroup: AgentGroup | null,
) {
  if (message.source_agent_id) {
    const agent = agents.find((a) => a.id === message.source_agent_id);
    if (agent) return agent.name;
  }
  if (message.source_group_id) {
    const group = groups.find((g) => g.id === message.source_group_id);
    if (group) return group.name;
  }
  if (message.source_type === "agent" && selectedGroup?.coordinator_agent_id) {
    const coordinator = agents.find(
      (a) => a.id === selectedGroup.coordinator_agent_id,
    );
    if (coordinator) return coordinator.name;
  }
  if (message.source_type === "member") return "你";
  if (message.source_type === "group" && selectedGroup)
    return selectedGroup.name;
  return sourceTypeLabel(message.source_type);
}

function resolveMessageAgentID(
  message: AgentGroupMessage,
  selectedGroup: AgentGroup | null,
) {
  if (message.source_agent_id) return message.source_agent_id;
  if (message.source_type === "agent")
    return selectedGroup?.coordinator_agent_id ?? "";
  return "";
}

function renderMessageMarkdown(
  text: string,
  agents: Agent[],
  groups: AgentGroup[],
) {
  return <Markdown>{decorateMessageMentions(text, agents, groups)}</Markdown>;
}

function decorateMessageMentions(
  text: string,
  agents: Agent[],
  groups: AgentGroup[],
) {
  const mentions = [
    ...agents.map((agent) => ({
      name: agent.name,
      replacement: `[@${escapeMarkdownLabel(agent.name)}](mention://agent/${agent.id})`,
    })),
    ...groups.map((group) => ({
      name: group.name,
      replacement: `**@${escapeMarkdownLabel(group.name)}**`,
    })),
  ]
    .filter((item) => item.name)
    .sort((a, b) => b.name.length - a.name.length);
  if (mentions.length === 0 || !text.includes("@")) return text;

  const parts: string[] = [];
  let index = 0;
  while (index < text.length) {
    const match = mentions
      .map((mention) => ({
        ...mention,
        at: text.indexOf(`@${mention.name}`, index),
      }))
      .filter((item) => item.at >= 0)
      .sort((a, b) => a.at - b.at || b.name.length - a.name.length)[0];
    if (!match) {
      parts.push(text.slice(index));
      break;
    }
    if (match.at > index) {
      parts.push(text.slice(index, match.at));
    }
    parts.push(match.replacement);
    index = match.at + match.name.length + 1;
  }
  return parts.join("");
}

function extractLeadingAgentMention(text: string, agents: Agent[]) {
  const trimmedStart = text.replace(/^\s+/, "");
  const agent = agents
    .filter((item) => item.name)
    .sort((a, b) => b.name.length - a.name.length)
    .find((item) => trimmedStart.startsWith(`@${item.name}`));
  if (!agent) return null;
  return {
    agent,
    content: trimmedStart.slice(agent.name.length + 1).trimStart(),
  };
}

function escapeMarkdownLabel(value: string) {
  return value.replace(/([\\[\]])/g, "\\$1");
}

function messageTypeLabel(message: AgentGroupMessage) {
  if (isSummaryMessage(message)) {
    return "汇总";
  }
  if (
    message.provenance?.source === "cli" &&
    message.message_type === "message"
  ) {
    return "协同记录";
  }
  switch (message.message_type) {
    case "request":
      return "request";
    case "result":
      return "reply";
    case "decision":
      return "decision";
    case "system":
      return "system";
    default:
      return "message";
  }
}

function isSummaryMessage(message: AgentGroupMessage) {
  return (
    message.provenance?.source === "agent_group_task" &&
    (message.message_type === "decision" || message.message_type === "result")
  );
}

function sourceTypeLabel(type: string) {
  switch (type) {
    case "agent":
      return "Agent";
    case "group":
      return "Group";
    case "system":
      return "System";
    default:
      return "Member";
  }
}

function StatusIcon({ status }: { status: string }) {
  if (status === "completed") {
    return <CheckCircle2 className="h-3.5 w-3.5 text-emerald-600" />;
  }
  if (status === "failed" || status === "cancelled") {
    return <XCircle className="h-3.5 w-3.5 text-destructive" />;
  }
  return <Clock className="h-3.5 w-3.5 text-muted-foreground" />;
}

function RuntimeStatusLabel({ status }: { status: string }) {
  return (
    <Status status={toUiStatus(status)}>
      <StatusIndicator />
      <StatusLabel>{status}</StatusLabel>
    </Status>
  );
}

function toUiStatus(status: string) {
  if (status === "failed" || status === "cancelled") return "offline";
  if (status === "running" || status === "completed" || status === "active") {
    return "online";
  }
  if (status === "queued" || status === "pending") return "degraded";
  return "maintenance";
}

function formatConversationTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return new Intl.DateTimeFormat(undefined, {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}
