# 依赖与配置

## 运行依赖

| 类型 | 默认/支持实现 | 相关路径 |
|-|-|-|
| HTTP 框架 | CloudWeGo Hertz | `backend/main.go`、`backend/api/` |
| Agent / Workflow Runtime | Eino | `backend/domain/agent/`、`backend/domain/workflow/`、`backend/go.mod` |
| 关系型数据库 | MySQL，OceanBase/NDB 相关适配 | `backend/infra/orm/`、`backend/infra/rdb/`、`docker/`、`helm/charts/opencoze/` |
| 缓存 | Redis 能力子集 | `backend/infra/cache/` |
| 对象存储 | MinIO、S3、TOS | `backend/infra/storage/`、`docker/`、`helm/` |
| 向量 / 文档检索 | Milvus、VikingDB、Elasticsearch、OceanBase SearchStore | `backend/infra/document/searchstore/` |
| 文档处理 | Parser、OCR、Rerank、Embedding | `backend/infra/document/`、`backend/infra/embedding/` |
| 消息队列 / EventBus | NSQ、Kafka、RocketMQ、NATS 等 | `backend/infra/eventbus/`、`docs/*eventbus*` |
| 前端包管理 | Rush 5.147.1 + PNPM 8.15.8 | `rush.json`、`common/config/rush/` |
| 前端构建 | Rsbuild / Rspack | `frontend/config/rsbuild-config/`、`frontend/apps/coze-studio/` |

## 模型配置

README 要求部署前配置模型服务，否则无法在 Agent、Workflow、App 构建时选择模型。配置入口在 `backend/conf/model/`：

1. 从 `backend/conf/model/template/` 复制模板。
2. 设置 `id`、`meta.conn_config.api_key`、`meta.conn_config.model`。
3. 后端依赖中支持 OpenAI、Volcengine Ark、Claude、Gemini、Qwen、DeepSeek、Ollama 等 provider。

不要把真实 API Key 提交到仓库；本地环境优先使用 `.env` 或部署平台 secret。

## Docker / Helm 配置

- `docker/docker-compose.yml`：普通 Web 环境。
- `docker/docker-compose-debug.yml`：本地 debug 中间件与服务。
- `docker/docker-compose-oceanbase*.yml`：OceanBase 变体。
- `docker/volumes/mysql/schema.sql` 与 `sql_init.sql`：初始化数据库。
- `docker/volumes/elasticsearch/`：ES 配置与索引初始化。
- `helm/charts/opencoze/`：Kubernetes 部署模板，覆盖 web、server、MySQL、Redis、Milvus、MinIO、RocketMQ、Elasticsearch、OceanBase 等资源。

## 配置修改原则

- 基础设施抽象优先：业务代码尽量依赖 `backend/infra/*` 的接口，不直接耦合具体实现。
- 新增云厂商或国产化组件时优先新增适配层，避免改领域模型。
- 前端依赖新增要写到对应包 `package.json`，再让 Rush/PNPM 同步锁文件。
- 修改 Docker/Helm 默认端口、账号、密码或公网暴露策略时同步检查安全专题。
