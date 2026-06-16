# AGENTS.md

## 仓库定位

- 仓库：`cychai/coze-studio`（远端 `https://github.com/cychai/coze-studio.git`）
- 上游形态：`github.com/coze-dev/coze-studio` 的开源前后端一体仓库
- 主要语言：Go（后端）、TypeScript/React（前端）、Thrift IDL（前后端协议）
- 服务入口：`backend/main.go` 启动 Hertz HTTP 服务，默认监听 `:8888` 并同时托管前端静态资源
- PSM：需要人工确认：当前仓库是开源 GitHub fork，`repo2psm` agent 未注册，仓库内仅发现 `backend/build.sh` 的 `RUN_NAME=hertz_service`，未发现标准 `PRODUCT.SUBSYSTEM.MODULE` PSM 定义。

一句话核心职责：需要人工确认：repotalk 当前无法为 `cychai/coze-studio` 或候选 `stone/coze-studio` 提供可用角色解释；基于 README、飞书技术分析文档与本地代码，本仓库是一个开源、可私有化部署的 AI Agent 开发平台，覆盖 Agent / App / Workflow / Plugin / Knowledge / Memory 等资源的可视化开发、调试、运行和部署。

## 阅读路线

1. 先读本文件，确认仓库边界、任务路由和高频约束。
2. 需要专题信息时进入 [`docs/AGENTS.md`](docs/AGENTS.md)。
3. 修改大模块前优先读取对应模块入口：
   - [`backend/AGENTS.md`](backend/AGENTS.md)：Go + Hertz + DDD 后端
   - [`frontend/AGENTS.md`](frontend/AGENTS.md)：Rush + React + TypeScript 前端 monorepo
   - [`idl/AGENTS.md`](idl/AGENTS.md)：Thrift 协议与生成链路
4. 前端基础设施问题可参考 [`.claude/agents/frontend-infrastructure-expert.md`](.claude/agents/frontend-infrastructure-expert.md)。

## 文档层级映射

| 标准层级 | 当前路径 | 职责 |
|-|-|-|
| L0 Root Entry | `AGENTS.md` | 仓库级入口、任务路由、核心护栏、维护基线 |
| L1 Index | `docs/AGENTS.md` | 专题导航与阅读顺序 |
| L2 Module Entry | `backend/AGENTS.md`、`frontend/AGENTS.md`、`idl/AGENTS.md` | 模块局部约束与常用命令 |
| L3 Knowledge | `docs/agents/*.md` | 架构、依赖、工作流、测试、运维、安全等专题 |
| L4 Skills / Tooling | `.claude/agents/*`、本地 Rush/Hertz/Make 脚本 | 可复用能力与工具入口 |

## 任务路由

| 任务类型 | 先读 | 重点路径 |
|-|-|-|
| 后端 API / 领域逻辑 | `backend/AGENTS.md`、`docs/agents/architecture.md` | `backend/api/`、`backend/application/`、`backend/domain/`、`backend/infra/` |
| 前端页面 / 组件 / 包 | `frontend/AGENTS.md`、`docs/agents/code-style.md` | `frontend/apps/coze-studio/`、`frontend/packages/`、`frontend/config/` |
| IDL / 接口协议 | `idl/AGENTS.md`、`docs/agents/workflows.md` | `idl/**/*.thrift`、`frontend/infra/idl/`、`backend/api/router/` |
| Docker / Helm / 本地启动 | `docs/agents/operations.md`、`docs/agents/dependencies.md` | `Makefile`、`docker/`、`helm/charts/opencoze/`、`scripts/setup/` |
| 安全相关 | `docs/agents/security.md` | `backend/api/middleware/`、`backend/conf/`、`README.md` 安全提示 |
| 测试 / CI | `docs/agents/testing.md`、`docs/agents/workflows.md` | `.github/workflows/`、`common/config/rush/command-line.json`、`backend/**/*_test.go`、`frontend/**/*.test.*` |

## 高频业务名词

| 术语 | 当前解释 | 定位线索 |
|-|-|-|
| Agent / 智能体 | 可配置 Prompt、模型、插件、知识库、记忆和工作流的 AI 应用单元；存在草稿、发布版本和运行态，运行时会把多种工具能力装配为 agent flow。需要人工确认：repo 级业务知识图谱未生成，解释由本地代码和飞书文档推断。 | `backend/domain/agent/singleagent/`、`backend/domain/conversation/agentrun/`、`frontend/packages/agent-ide/`、`idl/conversation/` |
| Workflow / 工作流 | 可视化编排的业务逻辑流程，由前端画布表达节点和连线，后端保存、发布并通过 Eino 等运行时执行；可作为 App/Agent 能力，也可包含子工作流。需要人工确认：repo 级业务知识图谱未生成。 | `backend/domain/workflow/`、`frontend/packages/workflow/`、`idl/workflow/` |
| Plugin / 插件 | 对外部 API、SaaS 能力、代码或 MCP 工具的封装，供 Agent 或 Workflow 调用；包含插件草稿、工具定义、认证/OAuth 与调用适配。需要人工确认：repo 级业务知识图谱未生成。 | `backend/domain/plugin/`、`frontend/packages/agent-ide/plugin-*`、`frontend/packages/studio/plugin-*`、`idl/plugin/` |
| Knowledge / 知识库 | 面向 RAG 的知识资源，包含文档、切片、索引、召回和存储适配；业务逻辑通过抽象 SearchStore/Parser/Rerank/Embedding 等能力屏蔽具体基础设施。需要人工确认：repo 级业务知识图谱未生成。 | `backend/domain/knowledge/`、`backend/infra/document/`、`frontend/packages/data/knowledge/` |
| IDL / Thrift 协议 | 前后端共同维护的接口契约，Thrift 文件描述请求/响应和路由，后端通过 Hertz 生成路由/模型，前端通过 idl2ts 工具链生成 TS 客户端。 | `idl/`、`backend/api/router/`、`backend/api/model/`、`frontend/infra/idl/` |

## 仓库级开发实践

- 不要在根目录使用裸 `npm install`；前端依赖由 Rush/PNPM 管理，优先使用 `rush update` 或 `node common/scripts/install-run-rush.js ...`。
- 修改 IDL 后要同时考虑后端生成代码、前端 TS 客户端和 `.github/workflows/idl.yaml` 的 Thrift 校验。
- 修改后端领域逻辑时保持 `api -> application -> domain -> infra` 的依赖方向；领域层依赖抽象接口，不直接绑定具体 MySQL/Redis/Milvus/S3 等实现。
- 修改前端包时遵守 Rush `level-*` 与 `team-*` 标签约束：低层包不能反向依赖高层业务包，L3 业务包避免跨团队直接复用。
- 涉及公网部署、账号注册、代码执行、文件/URL 抓取、OpenAPI 鉴权时先读安全专题。

## 常用命令速查

```bash
# 一键 Docker Web 环境
make web

# 本地 debug 环境：中间件 + Python + 后端
make debug

# 仅启动中间件
make middleware

# 后端构建 / 测试
make build_server
cd backend && go test ./...

# 前端安装 / 构建 / 测试 / lint
rush update
rush build
rush test
rush lint

# IDL 校验参考 CI
find idl -name '*.thrift' -print
```

## 维护基线

- 最近整理日期：2026-06-17
- 依据 commit：`22275b1c2661d35344a7493cffe401e8cc61cf8e`
- 维护方式：`init`
