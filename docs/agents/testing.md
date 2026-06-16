# 测试

## 验证时的注意点

- 后端最小验证：`cd backend && go test ./...`；CI 的后端测试会初始化 MySQL 并执行 `go test -race -v -coverprofile=coverage.out -gcflags="all=-l -N"`。
- 前端单包验证：进入具体 Rush project 后用 `rushx test`、`rushx test:cov`、`rushx lint` 或包内 `npm run test`。
- 前端全量验证：根目录使用 `rush test`、`rush build`、`rush lint`；大仓执行成本高，优先按变更范围选择增量命令。
- IDL 变更必须参考 `.github/workflows/idl.yaml` 校验 thrift 文件；同时确认前端和后端生成代码已同步。
- Docker/数据库相关变更建议先 `make middleware`，再运行后端相关测试或 `make sync_db` / `make sql_init`。
- 当前仓库测试文件很多，变更前先按目录定位已有用例，避免新增与既有测试风格不一致的孤立用例。
- 只改文档时可用链接检查、Markdown 结构检查和 `git diff --check` 作为最小验证。
