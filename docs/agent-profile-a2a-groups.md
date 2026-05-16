# Agent Profile、A2A 与 Team Runtime 架构说明

本文档描述 Multica 多 agent 的目标架构。当前实现先落地需求一：Agent Profile + Agent Workspace + Session/A2A Runtime Contract。需求二：Agent Group / Team Runtime 会基于这些基础能力继续实现。

## 目标

- 让每个 agent 拥有持久身份文件和持久 workspace。
- 让 session 和 agent-to-agent message 成为 Multica 平台的一等运行时对象。
- 后续支持 agent group/team 的讨论、委托、评审和结果回传。
- issue comment 只作为用户可见交付面；agent 内部协作走 session/A2A runtime。

## Agent Profile Contract

Agent profile 是一组命名文件，参考 OpenClaw workspace 的组织方式，但由 Multica 数据库、API 和 daemon 统一管理。

支持文件：

- `AGENTS.md`：运行规则、任务行为、安全边界。
- `SOUL.md`：人格、语气、表达方式和行为边界。
- `TOOLS.md`：本地工具、环境和命令约定。
- `USER.md`：用户、团队或业务上下文。
- `IDENTITY.md`：展示身份、角色和定位。
- `HEARTBEAT.md`：后台检查、主动任务和周期性工作清单。

这些文件存储在 `agent_profile_file` 中。daemon 在 agent 运行前把它们 materialize 到 agent 的持久 workspace，并注入到 task workdir。`agent.instructions` 暂时保留为兼容字段，后续 UI/CLI 应迁移到 profile files。

## Agent Workspace Contract

每个 agent 有一个独立于 task workdir 的持久 workspace。task workdir 仍用于单次任务执行，但不再承担 agent 身份存储。

daemon 本地推荐布局：

```text
~/.multica/workspaces/<workspace_id>/agents/<agent_id>/
  workspace/
    AGENTS.md
    SOUL.md
    TOOLS.md
    USER.md
    IDENTITY.md
    HEARTBEAT.md
    memory/
    skills/
  sessions/
  state.json
```

数据库中的 `agent_workspace` 记录期望状态、materialized 状态和错误信息；真实本地路径由 daemon 决定，因为同一个 workspace 可能被不同机器上的 daemon 执行。

## Session Runtime Contract

`agent_session` 是 Multica 自己的 session registry。它记录：

- 所属 `agent_id`
- parent session
- issue/chat/task/runtime 关联
- provider external session id
- 本地 workdir
- routing context
- lifecycle status

推荐 `session_key` 形态：

```text
agent:<agent_id>:main
agent:<agent_id>:task:<task_id>
agent:<agent_id>:chat:<chat_session_id>
agent:<agent_id>:a2a:<uuid>
agent:<agent_id>:subagent:<uuid>
```

Codex、OpenClaw、Claude 等 provider 自己的 session id 只能写入 `external_session_id`，不能作为 Multica 平台路由标识。

## A2A Message Contract

`agent_session_message` 是 session-to-session 的内部消息通道。消息必须携带 provenance，确保 child output 是证据，而不是更高优先级的新指令。

最小运行时能力：

- `session.send`：向另一个可见 session 发送消息。
- `session.history`：读取有界 session history。
- `session.spawn`：创建 child session 或 delegated run。
- `session.report`：向请求方返回结构化结果。

当前阶段先提供数据库、API 和 daemon 注入基础；工具层和 provider-native child lifecycle 在 Multica 能完整追踪后再启用。

## Agent Group / Team Runtime

Agent group 是后续阶段的目标能力。group 是可被指派任务的 agent 团队，内部包含成员、角色、协调策略、讨论 thread 和 group-to-group 委托权限。

核心对象规划：

- `agent_group`：团队身份和协调策略。
- `agent_group_member`：成员 agent 和角色。
- `agent_group_link`：group-to-group 委托 allowlist。
- `agent_group_thread`：内部讨论面。
- `agent_group_message`：讨论消息。
- `agent_delegation`：可审计的工作委托和结果。

Coordinator 行为：

1. 接收 issue 或 delegated task。
2. 打开 group thread。
3. 请求成员 agent 分析、实现、验证或评审。
4. 必要时委托给 allowlist 中的其他 group。
5. 汇总结构化报告。
6. 返回给请求 agent，或发布用户可见结果。

## Assignment Boundary

后续 issue 应支持 `assignee_type = 'agent_group'`。用户可以把工作指派给单个成员、单个 agent 或一个 team。team runtime 负责内部讨论和拆解，外部产品模型保持简单。

## 循环防护

- A2A message 必须携带 `source_session_id`、`target_session_id` 和 provenance。
- delegation 需要最大深度、最大并行数和 timeout。
- group-to-group 委托必须显式 allowlist。
- agent comment mention 保持一次性用户可见事件，不作为内部讨论总线。
- group 内部讨论不能触发 issue mention handler 循环。

## 阶段边界

当前阶段只实现：

1. `agent_profile_file`
2. `agent_workspace`
3. `agent_session`
4. `agent_session_message`
5. profile/session/A2A 最小 API
6. daemon profile materialization 和 task runtime 注入

下一阶段再实现：

1. group/team 数据模型
2. group thread 和 group message
3. delegation dispatcher
4. issue assign to group
5. group/team UI 和 runtime 工具
