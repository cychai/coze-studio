# docs/AGENTS.md

## 专题索引

| 主题 | 文档 | 适用场景 |
|-|-|-|
| 架构与调用链 | [`agents/architecture.md`](agents/architecture.md) | 判断前后端、IDL、领域层、基础设施层边界 |
| 多仓与协同 | [`agents/multi-repo.md`](agents/multi-repo.md) | 判断 GitHub fork、上游开源仓、内部候选仓和外部项目关系 |
| 开发工作流 | [`agents/workflows.md`](agents/workflows.md) | 本地启动、构建、IDL 变更、PR/CI 流程 |
| 依赖与配置 | [`agents/dependencies.md`](agents/dependencies.md) | 模型、数据库、缓存、对象存储、向量库、消息队列等依赖 |
| 代码风格 | [`agents/code-style.md`](agents/code-style.md) | 前端 Rush 包、后端 DDD、IDL、命名与依赖方向 |
| 测试 | [`agents/testing.md`](agents/testing.md) | 选择 Go / Vitest / Rush / CI 验证命令 |
| 运维与排障 | [`agents/operations.md`](agents/operations.md) | Docker、Helm、数据库迁移、ES 初始化、日志与环境变量 |
| 安全 | [`agents/security.md`](agents/security.md) | 公网部署、鉴权、SSRF、代码执行、文件上传等风险 |

## 模块入口

- 后端：[`../backend/AGENTS.md`](../backend/AGENTS.md)
- 前端：[`../frontend/AGENTS.md`](../frontend/AGENTS.md)
- IDL：[`../idl/AGENTS.md`](../idl/AGENTS.md)

## 外部输入摘要

- README 与仓库代码确认：Coze Studio 是 AI Agent 一站式开发平台，后端 Go/Hertz，前端 React/TypeScript，整体按微服务与 DDD 思路组织。
- 飞书技术解析确认：前端使用 Rush 5.147.1、PNPM 8.15.8、Node >=21、Rsbuild/Rspack、Semi Design、Zustand、Vitest；后端使用 Go、Hertz、Eino、GORM，并抽象 ChatModel、Embedding、SearchStore、EventBus、RDS、OSS 等基础能力。
- 飞书代码结构分析确认：仓库根目录主要由 `backend/`、`frontend/`、`common/`、`idl/`、`docker/`、`helm/`、`scripts/`、`Makefile` 构成；协作模式偏主干开发，发布时从主分支拉 release 分支。
- 本地代码确认：`rush.json` 当前包含 259 个 Rush project；`.github/workflows/` 覆盖前端增量构建/测试/lint、后端 Go 测试、IDL 校验和 license 检查。
