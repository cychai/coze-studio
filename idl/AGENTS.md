# idl/AGENTS.md

## 模块职责

`idl/` 存放 Coze Studio 的 Thrift API 契约，是前端客户端和后端 Hertz 路由/模型生成的共同输入。

## 目录地图

| 路径 | 职责 |
|-|-|
| `api.thrift`、`base.thrift` | 通用入口与基础类型 |
| `app/` | Bot、Project、Publish、Search、Task 等应用相关协议 |
| `conversation/` | 会话、消息、AgentRun 等协议 |
| `workflow/` | 工作流、trace、workflow service 协议 |
| `plugin/` | 插件开发与插件公共协议 |
| `permission/`、`passport/`、`upload/`、`resource/` | 鉴权、账号、上传和资源协议 |

## 修改约束

- 字段新增优先保持兼容；删除或改类型前确认前后端和已发布版本影响。
- 修改 thrift 后同步后端 `backend/api/model` / `backend/api/router` 和前端 `frontend/infra/idl` 生成产物。
- 参考 `.github/workflows/idl.yaml` 用 thriftgo/kitex 工具校验所有 thrift 文件。
- 不要只改协议不改 handler、application、domain 或前端调用方。
