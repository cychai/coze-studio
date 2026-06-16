# 开发工作流

## 环境准备

```bash
# 前端依赖
rush update

# Docker Web 环境
make web

# Debug 环境：中间件 + Python + 后端
make debug
```

`make web` 会在 `docker/.env` 不存在时从 `docker/.env.example` 复制，并用 `docker/docker-compose.yml` 启动完整 Web 环境。`make debug` 会准备 `docker/.env.debug`、启动 debug 中间件、配置 Python 并启动后端。

## 常见开发路径

### 后端 API 或领域逻辑

1. 确认 IDL 是否需要变更；不需要时只改 `backend/api/handler/`、`backend/application/`、`backend/domain/` 或 `backend/infra/`。
2. 保持 `api -> application -> domain -> infra` 的方向。
3. 本地至少运行相关 Go 测试；涉及数据库时先启动 `make middleware` 或使用测试 mock。

### 前端包或页面

1. 先在 `rush.json` 找到包名、路径和 `level-*` / `team-*` 标签。
2. 在具体包内使用 `rushx dev`、`rushx build`、`rushx test` 或根目录 `rush build/test/lint`。
3. 新增跨包依赖时确认依赖方向，不让低层包依赖高层业务包。

### IDL 变更

1. 修改 `idl/**/*.thrift`。
2. 重新生成或同步后端 Hertz/模型与前端 TS 客户端代码。
3. 参考 `.github/workflows/idl.yaml` 用 thriftgo/kitex 工具校验 thrift 语法。
4. 同步更新调用方和测试，避免只改协议不改实现。

## CI 工作流

| Workflow | 触发 | 主要内容 |
|-|-|-|
| `.github/workflows/ci.yml` | PR 到 main，前端/common/idl/rush 变化 | 增量 install、build、test:cov、lint、ts-check |
| `.github/workflows/ci@main.yml` | push main | 全量安装、构建、覆盖率测试、lint |
| `.github/workflows/ci@backend.yml` | 后端或 atlas 变化 | MySQL 初始化、`go test -race -cover`、benchmark |
| `.github/workflows/idl.yaml` | IDL 变化 | 遍历 thrift 文件并用 kitex 校验 |
| `.github/workflows/license-check.yaml` | push / PR | license-eye header 与依赖检查 |
| `.github/workflows/semantic-pull-request.yaml` | PR 标题变化 | 校验 `[type][scope] subject` 形式 |

## 提交规范

- PR 标题类型包含 `build`、`ci`、`docs`、`feat`、`fix`、`perf`、`refactor`、`style`、`test`、`chore`。
- 常见 scope 包含 `idl`、`frontend`、`backend`、`infra`、`app`、`singleagent`、`memory`、`search`、`workflow`、`prompt`、`knowledge`、`plugin`、`middleware`、`model`、`database`、`foundation`、`ci`。
- 前端可用 `rush commit` 进入仓库配置的 commitlint / lint-staged 流程。
