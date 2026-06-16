# 架构与调用链

## 总体结构

Coze Studio 是前后端同仓的 AI Agent 平台：

```text
coze-studio/
├── backend/   # Go + Hertz HTTP 服务，DDD 分层，静态资源托管
├── frontend/  # Rush + React + TypeScript monorepo，主应用 @coze-studio/app
├── common/    # Rush 公共脚本、autoinstallers、subspaces 与锁文件
├── idl/       # Thrift API 契约
├── docker/    # Docker Compose、本地中间件和初始化数据
├── helm/      # opencoze Helm chart
└── scripts/   # 构建、启动、数据库、Python 与云资源脚本
```

请求链路大致为：浏览器访问前端应用，前端通过由 IDL 生成或封装的客户端调用 `/api/**`、`/v1/**`、`/v3/**`；后端 Hertz 路由进入 `backend/api/handler/`，再由 `application/` 编排领域服务，领域服务通过 `infra/` 抽象访问数据库、缓存、对象存储、模型、向量检索和消息队列。

## 后端分层

| 层 | 路径 | 职责 |
|-|-|-|
| API 层 | `backend/api/` | Hertz handler、middleware、model、IDL 生成 router |
| 应用层 | `backend/application/` | 编排 API、领域服务与基础设施依赖注入 |
| 领域层 | `backend/domain/` | Agent、Workflow、Plugin、Knowledge、Memory、Conversation 等核心业务 |
| 跨领域接口 | `backend/crossdomain/` | 领域之间的模型、契约和防腐层 |
| 基础设施 | `backend/infra/` | Cache、RDB、Storage、Embedding、EventBus、SearchStore、Parser、CodeRunner 等具体适配 |
| 共享包 | `backend/pkg/`、`backend/types/` | 日志、错误、工具函数、常量、DDL 类型 |

启动入口 `backend/main.go` 的顺序固定：加载环境变量、设置日志、执行 `application.Init(ctx)`、创建 Hertz server、注册中间件和生成路由、托管静态资源。

## 前端分层

`rush.json` 当前登记 259 个项目，主要分布：`frontend/apps` 1 个、`frontend/packages` 239 个、`frontend/config` 7 个、`frontend/infra` 12 个。

| 层级 | 典型路径 | 职责 |
|-|-|-|
| L1 基础设施 | `frontend/config/`、`frontend/infra/`、`frontend/packages/arch/` | ESLint/TS/Rsbuild/Vitest 配置、IDL 工具链、基础 SDK、日志、HTTP、i18n |
| L2 共享能力 | `frontend/packages/common/`、部分 `components/` / `foundation/` | 跨业务组件、通用 UI、共享 hooks、状态与基础能力 |
| L3 业务域 | `frontend/packages/agent-ide/`、`workflow/`、`studio/`、`project-ide/`、`data/` | Agent IDE、工作流画布、工作区、知识库、插件等业务功能 |
| L4 应用入口 | `frontend/apps/coze-studio/` | 路由、应用装配、构建配置和静态产物入口 |

Rush 标签用于约束协作：常见 `team-arch`、`team-studio`、`team-automation`、`team-data`、`team-devops` 与 `level-1` 到 `level-4`。

## IDL 与生成链路

- `idl/**/*.thrift` 是前后端协议源头。
- 后端 `backend/api/router/coze/api.go` 为 Hertz generator 生成文件，不应手改。
- 前端 `frontend/infra/idl/` 包含 IDL parser、idl2ts generator、CLI、plugin、runtime 与 helper。
- `.github/workflows/idl.yaml` 会安装 thriftgo/kitex/thrift-gen-validator 并遍历校验所有 thrift 文件。

## 关键调用边界

- Handler 只负责请求绑定、鉴权上下文和响应组织，不承载复杂业务。
- Application 层负责跨领域编排，不把基础设施细节泄露到 API 层。
- Domain 层通过接口接收 repository / infra 能力，避免绑定具体数据库或云厂商。
- Infra 层通过适配器兼容 MySQL/NDB、Redis、MinIO/S3/TOS、Milvus/VikingDB/ES/OceanBase、Kafka/RMQ/NSQ/NATS 等实现。
