"use client";

import { useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@multica/core/api";
import { agentGroupKeys } from "@multica/core/agents";
import { useWorkspaceId } from "@multica/core/hooks";
import { useWorkspacePaths } from "@multica/core/paths";
import { agentListOptions } from "@multica/core/workspace/queries";
import { Button } from "@multica/ui/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@multica/ui/components/ui/dialog";
import { Input } from "@multica/ui/components/ui/input";
import { Label } from "@multica/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@multica/ui/components/ui/select";
import { Textarea } from "@multica/ui/components/ui/textarea";
import { useNavigation } from "../navigation";

export function CreateAgentGroupModal({ onClose }: { onClose: () => void }) {
  const wsId = useWorkspaceId();
  const paths = useWorkspacePaths();
  const router = useNavigation();
  const queryClient = useQueryClient();
  const { data: agents = [] } = useQuery(agentListOptions(wsId));

  const activeAgents = useMemo(
    () => agents.filter((agent) => !agent.archived_at && agent.runtime_id),
    [agents],
  );

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [coordinatorId, setCoordinatorId] = useState("");
  const [creating, setCreating] = useState(false);

  const canSubmit = name.trim() !== "" && coordinatorId !== "" && !creating;

  const handleSubmit = async () => {
    if (!canSubmit) return;
    setCreating(true);
    try {
      const group = await api.createAgentGroup(wsId, {
        name: name.trim(),
        description: description.trim(),
        coordinator_agent_id: coordinatorId,
        coordination_mode: "coordinator",
      });
      await queryClient.invalidateQueries({
        queryKey: agentGroupKeys.list(wsId),
      });
      toast.success("群组已创建");
      onClose();
      router.push(paths.teamDetail(group.id));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "创建群组失败");
      setCreating(false);
    }
  };

  return (
    <Dialog open onOpenChange={(open) => { if (!open) onClose(); }}>
      <DialogContent className="gap-0 overflow-hidden p-0 sm:max-w-xl">
        <DialogHeader className="border-b px-5 py-4">
          <DialogTitle className="text-base">新建群组</DialogTitle>
          <DialogDescription className="text-xs">
            选择一个协调智能体，后续可以在详情页继续添加成员和委派关系。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4 p-5">
          <div className="grid gap-1.5">
            <Label className="text-xs text-muted-foreground">名称</Label>
            <Input
              autoFocus
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="例如：发布系统迁移群组"
            />
          </div>

          <div className="grid gap-1.5">
            <Label className="text-xs text-muted-foreground">描述</Label>
            <Textarea
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              placeholder="这个群组负责的场景、边界或协作方式"
              className="min-h-24 resize-none"
            />
          </div>

          <div className="grid gap-1.5">
            <Label className="text-xs text-muted-foreground">协调智能体</Label>
            <Select
              value={coordinatorId}
              onValueChange={(value) => value && setCoordinatorId(value)}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder="选择一个在线智能体" />
              </SelectTrigger>
              <SelectContent>
                {activeAgents.map((agent) => (
                  <SelectItem key={agent.id} value={agent.id}>
                    {agent.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>

        <div className="flex justify-end gap-2 border-t px-5 py-3">
          <Button variant="ghost" onClick={onClose}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={!canSubmit}>
            {creating ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : null}
            创建
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
