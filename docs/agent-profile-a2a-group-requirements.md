# Multica 多 Agent 需求记录

本文档用于在实现前记录产品和工程需求。它只描述需求边界，不是最终技术设计。

## 背景

Multica 现在对 agent 的建模更接近“任务执行器”：

- issue 可以指派给某个 agent。
- daemon 为该 agent claim 队列里的任务。
- agent 收到任务上下文，并在某个 task workdir 中运行。
- agent 的身份和配置主要存在 `agent` 表上，例如 `instructions`、`model`、`custom_args`、`custom_env`、`mcp_config` 和 skills。

目标是把 Multica 做成真正的多 agent runtime。它可以参考 OpenClaw 的 agent workspace 和 session 模型，但需要产品化到 Multica 自己的数据库、API、daemon、CLI 和 UI 中。

## 需求一：Agent Profile + Agent Workspace + Session/A2A Runtime Contract

### 目标

每个 Multica agent 都必须拥有持久身份、持久 workspace、session 注册表，以及 agent-to-agent 通信契约。`SOUL.md` 只是其中一部分，系统还需要支持完整的 agent 定义文件和运行态。

### Agent Profile 文件

每个 agent 应该支持一组命名的 profile 文件：

- `AGENTS.md`：运行规则、任务行为、安全规则、工作方式。
- `SOUL.md`：人格、语气、边界、表达风格。
- `TOOLS.md`：本地工具约定、环境专属说明。
- `USER.md`：agent 需要知道的用户或团队上下文。
- `IDENTITY.md`：名称、角色、身份说明、展示线索。
- `HEARTBEAT.md`：主动检查、后台任务、周期性工作清单。

这些文件应该能通过 Multica 编辑、保存和版本化，而不是只存在 daemon 本机目录中。

### Agent Workspace

每个 agent 需要一个区别于临时 task workdir 的持久 workspace。持久 workspace 应该保存：

- profile 文件
- memory 文件
- skills
- agent 本地状态
- 必要时保存 provider 相关运行态

task workdir 仍然可以存在，但 task workdir 应该消费 agent profile 和 workspace contract，而不是成为 agent 上下文的唯一来源。

### Session Runtime

Multica 需要把 agent session 作为一等对象建模，包括：

- main agent session
- issue task session
- chat session
- subagent session
- A2A session
- group/thread session
- delegation session

Codex、OpenClaw、Claude 等 provider 自己的 session id 应该作为 external runtime id 存储。Multica 必须拥有自己的 session id/session key，不能把 provider session id 当成平台路由标识。

### A2A Runtime

agent-to-agent 通信应该是内部 runtime 流量，不应该直接使用普通 issue comment 作为主协议。

需要支持：

- 一个 agent 可以向另一个 agent session 发送消息。
- 一个 agent 可以 spawn 或 delegate 工作给另一个 agent。
- 子任务结果可以回传给父 session。
- 消息必须携带 provenance，确保 child output 是证据，而不是新的用户指令。
- 必须有循环防护和最大委托深度策略。
- issue comment 只作为用户可见交付面，不作为内部协作总线。

## 需求二：Agent Group / Team Runtime

### 目标

Multica 需要支持 agent group。group 是一个可以被指派任务的 agent 团队，内部有讨论线程和委托策略。

用户应该能把任务指派给：

- 单个成员
- 单个 agent
- agent group

### Group 模型

一个 group 应该包含：

- group 名称和描述
- 成员 agent
- 成员角色
- coordinator agent
- 可选 reviewer/observer
- 协作模式
- 允许咨询或委托的其他 group

预期成员角色：

- `coordinator`：接收任务、拆解任务、组织讨论、收敛并返回最终结果。
- `member`：执行被分配的调查、实现、分析或验证任务。
- `reviewer`：评审方案或输出结果。
- `observer`：可以查看上下文，但默认不接收执行任务。

### Group-to-Group 委托

一个 group 在策略允许时，应该可以向其他 group 委托或咨询。

示例一：

1. 用户把 issue 指派给 Agent A。
2. Agent A 判断需要架构输入。
3. Agent A 把子任务委托给 Architecture Group。
4. Architecture Group 的 coordinator 打开内部 group thread。
5. Architecture Group 成员在内部 thread 中讨论并形成方案。
6. coordinator 把结构化结果返回给 Agent A。
7. Agent A 综合 group 结果后回复用户或更新 issue。

示例二：

1. 用户直接把 issue 指派给 DevOps Group。
2. DevOps Group coordinator 拆解任务：
   - 一个 agent 检查 Kubernetes。
   - 一个 agent 检查 CI/CD。
   - 一个 agent 检查日志和监控。
3. group 成员在内部 thread 中讨论。
4. coordinator 产出最终答案。
5. 只有最终答案会发布到 issue 或用户可见界面。

### Group 内部讨论面

group 讨论必须是独立的内部 thread：

- group message 不能刷屏 issue comment。
- coordinator 可以查询讨论历史。
- 讨论需要支持 agent 消息、group system 消息和最终结果消息。
- group thread 可以关联 issue、chat、parent session 或 delegation。

### Delegation 结果格式

被委托的工作应该返回结构化结果：

- summary
- decision 或 recommendation
- evidence
- risks
- unresolved questions
- next actions
- 必要时引用文件、命令、日志或 issue comment

### 策略要求

runtime 必须支持：

- 最大委托深度
- 最大并行委托数
- group 间委托 allowlist
- 超时和取消
- 审计轨迹，记录谁把什么任务委托给了谁
- 明确区分内部讨论和用户可见交付

## 第一阶段非目标

- 在 Multica 能追踪 child lifecycle 前，不直接开启 provider-native multi-agent。
- 不把 issue comment 当成主要 A2A 协议。
- 不把所有 profile 文件折叠回单个 `instructions` 文本字段。
- 默认不把 group 内部讨论暴露给用户。

## 第一阶段实现里程碑

第一阶段只建立需求一的平台基础模型：

- profile files 的数据库 schema
- agent workspace 的数据库 schema
- session 的数据库 schema
- A2A message 的数据库 schema
- profile/session/A2A 的后端 API 和 sqlc queries
- daemon materialization
- task runtime 注入 profile/workspace 上下文

## 第二阶段实现里程碑

第二阶段再实现需求二：

- agent group 的数据库 schema
- group member 和 group link 的数据库 schema
- group thread 和 group message 的数据库 schema
- delegation 的数据库 schema
- group coordinator runtime
- issue assign to group
- group/team 管理 UI
- group-to-group 委托和审计

provider-native child agent 重新启用，应在 Multica 能追踪 child session、delegation 和 group thread lifecycle 后再做。
