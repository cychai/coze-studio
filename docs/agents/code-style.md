# 代码风格与组织约束

## 后端

- 保持 DDD 分层：`api` 只做入口，`application` 做编排，`domain` 放业务规则，`infra` 做技术适配。
- 生成文件不要手改：`backend/api/router/coze/api.go` 明确标记为 Hertz generator 生成。
- 新领域建议按既有模式组织：`entity/`、`repository/`、`service/`、`internal/dal/`、`internal/convert/`。
- 领域层需要外部能力时定义接口或组件结构，依赖注入到 service 中。
- 错误处理优先使用仓库内 `backend/pkg/errorx` 与 `backend/types/errno` 风格。
- 日志使用 `backend/pkg/logs`，避免直接散落 `fmt.Println` 到业务路径。

## 前端

- 使用 TypeScript、React 18、Zustand、Semi Design / `@coze-arch/coze-design`、TailwindCSS 等既有技术栈。
- 包命名和路径要匹配 Rush project；新增包必须登记到 `rush.json` 并设置合适 `team-*` / `level-*` 标签。
- `level-1` 基础设施包应保持稳定、低耦合和更高测试要求；`level-3` 业务域包不应被低层反向依赖。
- 不要跨业务团队随意复用 L3 包；确有跨域复用需求时沉淀到 L2 / common 层。
- 包内优先使用仓库统一 ESLint、TS、Stylelint、Vitest、Rsbuild 配置。
- 前端路径中的 `*-adapter`、`*-base`、`*-interface` 通常表达适配、基础能力或接口边界，修改前先确认调用方。

## IDL

- Thrift 是前后端契约源头，字段新增优先保持兼容。
- IDL 修改要同步生成代码和业务实现；不要只改 `idl/`。
- 路由注解影响后端 Hertz 注册和前端客户端能力，修改前搜索现有调用。

## 文档与配置

- 面向 agent 的稳定知识写入 `AGENTS.md` / `docs/agents/*.md`；一次性排查记录不要混入长期文档。
- README、CLAUDE.md、AGENTS.md 若表达相同事实，应保持命令、版本、目录数量一致。
- 变更 `Makefile`、`rush.json`、`common/config/rush/`、`.github/workflows/` 时同步更新工作流专题。
