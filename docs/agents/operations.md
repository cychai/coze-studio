# 运维、部署与排障

## 本地启动

```bash
# 完整 Web 服务，默认访问 http://localhost:8888
make web

# debug 环境：准备 env、中间件、Python、后端
make debug

# 只启动中间件
make middleware

# 停止 debug profile
make down

# 停止普通 Web compose
make down_web
```

`make clean` 会删除 `./docker/data`，会清理本地容器数据；执行前确认不需要保留本地数据库、对象存储或索引数据。

## 构建与资源

- `make fe` 调用 `scripts/build_fe.sh` 构建前端静态资源。
- `make server` 若 `bin/resources/static` 不存在会先构建前端，再以 `APP_ENV=debug` 启动后端。
- `make build_server` 构建 Go server。
- `backend/build.sh` 默认产物名为 `hertz_service`。

## 数据库与索引

| 命令 | 作用 |
|-|-|
| `make sync_db` | 用 Docker profile 同步数据库 schema |
| `make dump_db` | 从数据库导出 schema / migration 相关文件 |
| `make sql_init` | 初始化 SQL 数据 |
| `make atlas-hash` | 重新计算 atlas migration hash |
| `make setup_es_index` | 初始化 Elasticsearch index |

## Helm 部署

`helm/charts/opencoze/` 提供 Kubernetes chart，包含 server/web、MySQL、Redis、Milvus、MinIO、RocketMQ、Elasticsearch、OceanBase 等模板。修改 chart 时同步检查：

- values 默认值是否与 Docker / README 保持一致。
- Secret / ConfigMap 是否包含敏感值或明文默认密码。
- init job 与服务启动顺序是否匹配。
- 模型配置、ES 索引、数据库初始化脚本是否随版本更新。

## 排障入口

- 后端启动失败：先看 `.env` / `.env.debug`、`APP_ENV`、`LISTEN_ADDR`、模型配置与中间件连通性。
- 前端构建失败：先看 Rush project、包依赖、`common/config/rush/pnpm-config.json`、Rsbuild 配置和 Node 版本。
- API 404：先确认 IDL 路由、生成的 `backend/api/router/coze/api.go` 和 handler 是否同步。
- 数据库问题：检查 `docker/volumes/mysql/schema.sql`、Atlas migration、MySQL 容器状态和连接串。
- 向量检索问题：检查 SearchStore 实现、Milvus/ES/OceanBase 配置和 embedding provider。
