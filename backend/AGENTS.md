# backend/AGENTS.md

## 模块职责

Go 后端提供 Coze Studio 的 HTTP API、领域服务、运行时编排和基础设施适配。入口是 `main.go`，默认加载 `.env` / `.env.<APP_ENV>`，初始化应用依赖后启动 Hertz server。

## 目录地图

| 路径 | 职责 |
|-|-|
| `api/` | Hertz handler、middleware、IDL 生成 model/router |
| `application/` | 应用服务层，连接 API、领域服务和基础设施依赖 |
| `domain/` | 核心业务领域：agent、workflow、plugin、knowledge、memory、conversation、permission 等 |
| `crossdomain/` | 领域间模型和接口，避免直接互相穿透实现 |
| `infra/` | 基础设施抽象与实现：cache、rdb、storage、document、embedding、eventbus、coderunner 等 |
| `conf/` | 模型、插件、prompt、workflow、admin 等配置 |
| `pkg/`、`types/` | 公共工具、日志、错误、常量和 DDL 类型 |
| `internal/` | 测试工具与 mock |

## 常用命令

```bash
make middleware
make server
make build_server
cd backend && go test ./...
```

## 修改约束

- 保持 `api -> application -> domain -> infra` 的依赖方向。
- `api/router/coze/api.go` 是生成文件，不要手改。
- 新增基础组件时优先新增 `infra` 适配实现，不要让领域层直接依赖具体 SDK。
- 修改模型、插件、数据库、对象存储或代码执行相关逻辑时同步检查安全专题。
