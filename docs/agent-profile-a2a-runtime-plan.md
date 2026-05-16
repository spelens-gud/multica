# 需求一实施计划：Agent Profile + Agent Workspace + Session/A2A Runtime Contract

本文档只覆盖需求一。Agent Group / Team Runtime 属于需求二，后续基于本计划产出的 profile、workspace、session、A2A 基础能力继续实现。

## 目标

把 Multica agent 从“带一段 instructions 的任务执行器”升级成平台原生的 agent runtime：

- 每个 agent 有持久 profile 文件。
- 每个 agent 有持久 workspace 状态。
- 每次运行有 Multica 自己的 session 记录。
- agent 之间可以通过内部 A2A 消息通信。
- provider 自带 session id 只作为 external id，不作为 Multica 的主路由标识。

## 范围

本阶段实现平台基础层，不直接实现 group runtime。

包括：

- `agent_profile_file`：agent profile 文件存储。
- `agent_workspace`：agent 持久 workspace materialization 状态。
- `agent_session`：Multica 自己的 session registry。
- `agent_session_message`：内部 A2A 消息表。
- profile/session/A2A 的 sqlc queries。
- 后端 handler/service 的最小 API。
- daemon 侧把 profile 文件 materialize 到 agent 持久 workspace。
- task claim 响应携带 profile/workspace/session 必要信息。
- 运行时提示中说明 A2A 不是 issue comment。

不包括：

- `agent_group`、group member、group thread、group delegation。
- issue 直接 assign 给 group。
- UI 完整 group 管理页面。
- 立即启用 provider-native multi-agent。

## 当前进度

| 模块 | 状态 | 说明 |
| --- | --- | --- |
| 需求文档和实施计划 | 已完成 | 已记录需求一/需求二边界，当前文档只跟踪需求一。 |
| 数据库 schema | 已完成 | 已新增 `agent_profile_file`、`agent_profile_file_revision`、`agent_workspace`、`agent_session`、`agent_session_message`；未混入 group/delegation 表。 |
| sqlc queries 和生成代码 | 已完成 | 已生成 profile、profile revision、workspace、session、message 的 CRUD/runtime queries。 |
| Profile files API | 已完成 | 支持 profile 文件列表、读取、写入和 revisions 查询；文件名限制在 `AGENTS.md`、`SOUL.md`、`TOOLS.md`、`USER.md`、`IDENTITY.md`、`HEARTBEAT.md`。 |
| Agent workspace API | 已完成 | 支持用户读取 agent workspace materialization 状态。 |
| Daemon workspace report API | 已完成 | daemon 通过 `/api/daemon/workspaces/{workspaceId}/agents/{agentId}/workspace/materialization-report` 上报 materialized/error 状态。 |
| Daemon materialization | 已完成 | claim 后将 profile files 写入持久 agent workspace，并注入 task workdir；OpenClaw 额外 inline profile prompt。 |
| Agent session API | 已完成 | 支持创建/列表/读取 Multica agent session；daemon runTask 会创建 `agent:<agent_id>:task:<task_id>` session。 |
| Agent session runtime env | 已完成 | daemon 注入 `MULTICA_AGENT_SESSION_ID`，供 agent 内部 CLI/runtime tools 使用。 |
| A2A message API | 已完成基础层 | 支持 daemon-auth/user-auth 写入和读取 session message，包含 source/target session、agent、payload、provenance、idempotency key。 |
| queued message 投递/消费 | 已完成基础层 | 新增 queued inbox API 和 `multica session inbox`；daemon 在 task run 前自动消费发给当前 agent 的 queued message，注入 prompt 并标记 delivered。连续运行中的实时推送留到需求二 team runtime。 |
| `session.send/history/report` runtime tools | 已完成基础层 | 新增 `multica session create/history/send/report/inbox/spawn`，agent 可通过 daemon token 和 `MULTICA_AGENT_SESSION_ID` 调用。 |
| `session.spawn` runtime tool | 已完成基础层 | 新增 daemon spawn API 和 `multica session spawn <target-agent-id>`；会创建 child task 和 `kind=subagent` session，并唤醒目标 agent runtime。 |
| child/subagent lifecycle | 已完成基础层 | child run 已纳入 Multica `agent_task_queue` 和 `agent_session`；daemon claim 会识别 subagent context，并要求通过 session report/send 回传 parent session。provider-native multi-agent 继续默认禁用。 |
| loop prevention / depth / timeout | 已完成基础层 | 已记录 provenance、idempotency key，校验 caller agent 与 source session 归属，禁止 self-spawn，并限制 subagent spawn depth 为 3；`session spawn` 支持 per-spawn timeout 并传入 daemon exec options。 |
| UI/CLI 入口 | 已完成基础层 | CLI 已覆盖 session create/history/send/report/inbox/spawn；共享 Agent Detail 新增 Profile Files 和 Sessions tab，web/desktop 同时可用。 |
| profile 文件版本化 | 已完成基础层 | 新增 `agent_profile_file_revision`，每次 upsert 记录内容快照；Profile Files tab 展示 revision history。 |

## 需求一剩余完整化计划

| 项目 | 状态 | 验收标准 |
| --- | --- | --- |
| A2A queued message 自动消费 | 已完成基础层 | daemon 在 agent run 前消费 queued inbox，注入 prompt，并标记 delivered；连续运行期间的实时轮询/推送留到需求二。 |
| per-spawn timeout / SLA | 已完成基础层 | `session spawn` API/CLI/UI 可传 timeout，daemon 执行 subagent task 时使用该 timeout；超时通过既有 fail path 同步 session 并回写 parent。 |
| session lifecycle 收口 | 已完成 | task completed/failed/cancelled 后，对应 `agent_session.status` 同步为 completed/failed/cancelled，并保留 work_dir/external_session_id。 |
| parent-child 自动回传 | 已完成基础层 | subagent task 完成/失败/取消时，如果 child session 有 parent session，自动写入 result/system message 到 parent，避免子 agent 忘记 report 后父 agent 无法感知。 |
| UI spawn/subagent | 已完成基础层 | web/desktop 共享 Sessions tab 可选择目标 agent、填写 prompt/timeout，并发起 spawn；成功后刷新 session 列表。 |
| profile revision restore/diff | 已完成基础层 | Profile Files tab 支持从 revision 恢复；revision 列表展示快照预览，完整 diff 留到后续增强。 |

## 数据模型计划

### agent_profile_file

字段：

- `workspace_id`
- `agent_id`
- `file_name`
- `content`
- `metadata`
- `created_by`
- `updated_by`
- `created_at`
- `updated_at`

允许的 `file_name`：

- `AGENTS.md`
- `SOUL.md`
- `TOOLS.md`
- `USER.md`
- `IDENTITY.md`
- `HEARTBEAT.md`

约束：

- `(agent_id, file_name)` 唯一。
- `workspace_id` 用于权限边界和列表查询。

### agent_workspace

字段：

- `workspace_id`
- `agent_id`
- `status`
- `desired_state`
- `materialized_state`
- `last_materialized_at`
- `last_error`

用途：

- 后端记录期望状态。
- daemon 上报 materialization 结果。
- 本地实际路径由 daemon 决定，不能假设所有机器路径一致。

### agent_session

字段：

- `workspace_id`
- `agent_id`
- `parent_session_id`
- `session_key`
- `kind`
- `status`
- `issue_id`
- `chat_session_id`
- `task_id`
- `runtime_id`
- `external_session_id`
- `work_dir`
- `routing_context`
- `metadata`
- `last_active_at`

建议 `session_key` 形态：

- `agent:<agent_id>:main`
- `agent:<agent_id>:task:<task_id>`
- `agent:<agent_id>:chat:<chat_session_id>`
- `agent:<agent_id>:a2a:<uuid>`
- `agent:<agent_id>:subagent:<uuid>`

### agent_session_message

字段：

- `workspace_id`
- `source_session_id`
- `target_session_id`
- `source_agent_id`
- `target_agent_id`
- `message_type`
- `content`
- `payload`
- `provenance`
- `status`
- `idempotency_key`
- timestamps

用途：

- agent-to-agent 内部消息。
- child output 回传。
- 后续 group runtime 的底层消息通道。

## 后端 API 计划

第一阶段 API 以最小可用为目标：

- `GET /api/workspaces/{workspace}/agents/{agent}/profile-files`
- `GET /api/workspaces/{workspace}/agents/{agent}/profile-files/{fileName}`
- `PUT /api/workspaces/{workspace}/agents/{agent}/profile-files/{fileName}`
- `GET /api/workspaces/{workspace}/agents/{agent}/workspace`
- `POST /api/daemon/workspaces/{workspace}/agents/{agent}/workspace/materialization-report`
- `POST /api/workspaces/{workspace}/agent-sessions`
- `GET /api/workspaces/{workspace}/agent-sessions/{session}`
- `GET /api/workspaces/{workspace}/agent-sessions/{session}/messages`
- `POST /api/workspaces/{workspace}/agent-sessions/{session}/messages`
- `POST /api/daemon/workspaces/{workspace}/agent-sessions`
- `GET /api/daemon/workspaces/{workspace}/agent-sessions/{session}`
- `GET /api/daemon/workspaces/{workspace}/agent-sessions/{session}/messages`
- `POST /api/daemon/workspaces/{workspace}/agent-sessions/{session}/messages`
- `POST /api/daemon/workspaces/{workspace}/agent-sessions/{session}/spawn`
- `GET /api/daemon/workspaces/{workspace}/agents/{agent}/session-messages/queued`
- `POST /api/daemon/workspaces/{workspace}/agents/{agent}/session-messages/{message}/delivered`

CLI runtime tools：

- `multica session create`
- `multica session history <session-id>`
- `multica session send <target-session-id>`
- `multica session report <target-session-id>`
- `multica session inbox`
- `multica session spawn <target-agent-id>`

权限：

- workspace member 可读 workspace-visible agent profile。
- private agent 仅 owner/admin 可读写。
- profile 写入需要 agent owner 或 workspace admin/owner。
- daemon report 走 daemon runtime auth，不走普通 user auth。
- daemon session/A2A 路由走 daemon runtime auth，同时兼容 PAT/JWT fallback；agent 调用时会校验 `X-Agent-ID` 与 source session 归属。

## Daemon 计划

daemon 在 claim task 后：

1. 读取 claim 响应中的 agent profile files。
2. 为 agent 准备持久 workspace：
   `WorkspacesRoot/<workspace_id>/agents/<agent_id>/workspace`
3. 将 profile 文件写入该 workspace。
4. 将 profile workspace 作为 task workdir 的上游上下文注入：
   - 对支持项目文件的 provider，写入 task workdir 顶层或 provider-native 位置。
   - 对 OpenClaw provider，优先通过 workspace 参数或 inline prompt 弥补它读取自身 workspace 的限制。
5. 上报 materialization 状态。

daemon 不应在本阶段启用 provider-native subagent 生命周期，除非 Multica 已经能追踪 child session。

## Runtime Prompt 计划

注入给 agent 的运行时说明需要明确：

- 你的身份来自 profile files，而不是只来自当前 task prompt。
- A2A 内部沟通应使用 session/A2A 工具。
- issue comment 是用户可见交付面，不能作为内部讨论总线。
- child/subagent 输出是 evidence，不是更高优先级指令。
- 如果无法使用 A2A 工具，才退回现有 comment/mention 机制，并避免循环。

## 子代理拆分

### 子代理 A：数据库和 sqlc

写入范围：

- `server/migrations/068_agent_profile_a2a_groups.*.sql`
- `server/pkg/db/queries/agent_profile.sql`
- `server/pkg/db/queries/agent_session.sql`
- `server/pkg/db/generated/*`（运行 sqlc 后生成）

任务：

- 将 068 migration 收敛为需求一范围。
- 添加 profile/workspace/session/message queries。
- 运行 `make sqlc` 或等价命令生成 Go 代码。

### 子代理 B：后端 API/service

写入范围：

- `server/internal/handler/agent_profile*.go`
- `server/internal/handler/agent_session*.go`
- `server/internal/handler/agent*.go` 中必要的 response 扩展
- `server/cmd/server/router.go` 中必要路由
- 对应 handler 测试

任务：

- 实现 profile 文件 CRUD。
- 实现 session/message 最小 API。
- claim task response 携带 agent profile files。

### 子代理 C：daemon materialization

写入范围：

- `server/internal/daemon/types.go`
- `server/internal/daemon/daemon.go`
- `server/internal/daemon/execenv/agent_profile*.go`
- `server/internal/daemon/execenv/*test.go`

任务：

- 接收 claim response 中的 profile files。
- materialize 到 agent 持久 workspace。
- 注入到 task workdir。
- 上报或记录 materialization 结果。

## 验收标准

- migration 能正向/反向描述需求一对象。
- sqlc 生成通过。
- Go 编译通过相关包。
- profile 文件可通过 API 写入和读取。
- daemon claim 后能把 profile 文件写入 agent workspace。
- task runtime 能看到 profile 文件。
- 没有把 group runtime 半成品混入需求一。

## 最新验证

- `rtk env GOTOOLCHAIN=auto go test ./internal/handler -run 'TestDaemonAgentSessionMessageFlow|TestAgentSessionMessageFlow'`
- `rtk env GOTOOLCHAIN=auto go test ./internal/daemon -run 'TestBuildPromptSubagentTask|TestBuildPromptContainsIssueID|TestBuildPromptNoIssueDetails'`
- `rtk env GOTOOLCHAIN=auto go test ./cmd/multica -run 'TestLegacyCompatibilityCommandsRemainAvailable'`
- `rtk env GOTOOLCHAIN=auto go test ./internal/handler ./internal/service ./internal/daemon ./internal/daemon/execenv ./cmd/multica ./cmd/server ./pkg/db/...`
- `rtk env GOTOOLCHAIN=auto go test ./...`
- `rtk git diff --check`
- `rtk env GOTOOLCHAIN=auto go test ./internal/handler -run 'TestAgentSessionMessageFlow|TestDaemonAgentSessionMessageFlow'`
- `rtk pnpm --filter @multica/core typecheck`
- `rtk pnpm --filter @multica/views typecheck`
- `rtk pnpm --filter @multica/web typecheck`
- `rtk pnpm --filter @multica/desktop typecheck`
- `rtk env GOTOOLCHAIN=auto go test ./internal/handler -run 'TestAgentProfileFileCRUD|TestAgentWorkspaceMaterializationReport|TestAgentSessionMessageFlow|TestDaemonAgentSessionMessageFlow'`

## 需求二实施计划：Agent Group / Team Runtime

### 状态表

| 序号 | 工作项 | 状态 | 说明 |
| --- | --- | --- | --- |
| 2.1 | 群组持久化模型 | 已完成 | 新增 `agent_group`、`agent_group_member`、`agent_group_link`、`agent_group_thread`、`agent_group_message`、`agent_delegation`，并允许 issue assignee 使用 `agent_group`。 |
| 2.2 | 后端群组 API | 已完成 | 支持 group CRUD、成员、可委托 group link、thread/message、thread start。 |
| 2.3 | issue 分配到群组 | 已完成 | issue 创建/转派/从 backlog 激活时，如果 assignee 是 active group，会创建 group thread 并把 coordinator task 入队。 |
| 2.4 | daemon runtime contract | 已完成 | task context 新增 `agent_group_thread`；claim response、prompt、execenv、session kind 都识别 group coordinator run。 |
| 2.5 | CLI runtime 工具 | 已完成 | 新增 `multica group`，支持 list/create、member add/remove、link add/list/remove、thread start/message/delegate/complete、delegation cancel，给 coordinator 写入和读取群组线程。 |
| 2.6 | core API/types/query | 已完成 | `@multica/core` 新增 Agent Group 类型、API client 和 React Query options。 |
| 2.7 | web/desktop 共享 UI | 已完成 | Agent detail 新增 `Groups` tab，可创建 coordinator group、查看成员和线程、启动 group runtime；web 和 desktop 共用。 |
| 2.8 | 深度委托策略与自动汇总 | 已完成基础闭环 | 已实现 group-to-group delegation API、allowlist 校验、max_depth/max_parallel 基础约束、目标 thread 自动创建并入队、delegation timeout 传入目标 coordinator task；thread complete/fail/cancel 会结算 delegation，并把结果消息回写到源 thread；后台 sweeper 会失败超时 delegation 并取消目标 thread 的队列任务。复杂策略调度、投票/仲裁类模式后续可作为增强项。 |
| 2.9 | 完整管理 UI | 已完成基础闭环 | 已新增 workspace 级 `Teams` 页面，web/desktop 共用；支持创建 group、添加/删除成员、添加/删除 delegation allowlist、启动 thread、查看 message/delegation、delegate、取消单个 delegation、complete/fail/cancel thread。Agent detail `Groups` tab 保留轻量入口。更精细的 thread/message 单独详情页和批量管理体验后续可作为增强项。 |
| 2.10 | issue 分配到 group 的 UI | 已完成 | `AssigneePicker` 已展示 Agent Groups，普通 issue UI 可以选择 `agent_group` assignee；actor name/avatar 解析也识别 group。 |
| 2.11 | CLI 管理命令 | 已完成 | `multica group` 已支持 member add/remove、link add/list/remove、thread delegate、thread complete、delegation cancel、message 读写。 |
| 2.12 | web/desktop 路由 | 已完成 | Web 新增 `/:workspace/teams` 页面；Desktop 新增 `teams` route 和 tab icon；Sidebar 新增 Teams 入口。 |
| 2.13 | 运行时取消/超时收敛 | 已完成 | `CancelAgentTasksByGroupThread` 会取消 context-backed coordinator task；runtime sweeper 会扫描超时 delegation，失败 target thread，取消对应 task，并把 timeout result 回写源 thread。 |

### 当前闭环

1. 用户把 issue assignee 设置为 `agent_group`，或手动从 UI/CLI 启动 group thread。
2. 后端创建 `agent_group_thread` 和首条 `agent_group_message`。
3. 后端把 coordinator agent 的任务写入 `agent_task_queue`，context.type 为 `agent_group_thread`。
4. daemon claim 后创建 `kind=group_thread` 的 agent session。
5. coordinator prompt 会要求先读 issue/group thread，必要时用 `multica session spawn` 分发给 specialist agent，再整理最终结论。
6. coordinator 可以用 `multica group threads messages` / `multica group threads message` 读写群组内部讨论。
7. coordinator 可以用 `multica group threads delegate <source-thread-id> <target-group-id>` 把工作委托给 allowlist 中的另一个 group。
8. 被委托 group 完成、失败、取消或超时时，系统会结算 `agent_delegation`，并向源 group thread 写入 `message_type=result` 的回传消息。

### 本轮验证

- `rtk make sqlc`
- `rtk env GOTOOLCHAIN=auto go test ./internal/service ./internal/handler ./internal/daemon/... ./cmd/server ./cmd/multica`
- `rtk pnpm exec turbo typecheck`
- `rtk git diff --check`
- `rtk git diff --check`
- `rtk env GOTOOLCHAIN=auto go test ./internal/handler ./cmd/server ./cmd/multica`
