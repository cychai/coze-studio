# frontend/AGENTS.md

## 模块职责

前端是 Rush 管理的 React + TypeScript monorepo，主应用为 `frontend/apps/coze-studio`，业务能力拆分到 259 个 Rush project 中。

## 目录地图

| 路径 | 职责 |
|-|-|
| `apps/coze-studio/` | 主应用入口、路由、应用装配和构建配置 |
| `packages/arch/` | 基础 SDK、HTTP、日志、i18n、环境、hooks、typings 等 |
| `packages/common/` | 跨业务通用组件和工具 |
| `packages/agent-ide/` | Agent IDE、Prompt、工具、插件、调试和发布体验 |
| `packages/workflow/` | 工作流节点、画布、变量、playground 与调试能力 |
| `packages/studio/` | 工作区、插件、发布、mockset、open platform 等业务能力 |
| `packages/data/` | 知识库、记忆、数据相关功能 |
| `config/` | ESLint、TS、Rsbuild、Tailwind、Stylelint、Vitest 配置包 |
| `infra/` | IDL 工具链、自定义 ESLint 插件、Rush 插件与工具 |

## 常用命令

```bash
rush update
rush build
rush test
rush lint
cd frontend/apps/coze-studio && npm run dev
```

## 修改约束

- 不要在根目录或包目录绕过 Rush 随意安装依赖；新增依赖后同步 Rush 锁文件。
- 新增包必须登记 `rush.json`，并设置合适 `team-*` / `level-*` 标签。
- 低层包不依赖高层业务包；L3 业务包跨团队复用前优先沉淀到 L2。
- 修改 `frontend/infra/idl/` 时同步确认 `idl/`、后端 API 和生成客户端。
