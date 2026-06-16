# 安全边界

## README 明示风险

公开网络部署前必须评估安全风险。README 已点名的风险包括：

- 账号注册功能
- Workflow 代码节点中的 Python 执行环境
- Coze Server 监听地址配置
- SSRF（服务端请求伪造）
- 部分 API 的水平越权风险

安全问题不要创建公开 GitHub Issue，应按 README 指引通过 ByteDance 安全中心或安全邮箱披露。

## 后端高风险区域

| 区域 | 风险 | 检查点 |
|-|-|-|
| `backend/api/middleware/` | 鉴权、Session、OpenAPI token、CORS | 修改鉴权顺序时确认 `main.go` 中 middleware 顺序要求 |
| `backend/infra/coderunner/` | Python/JS 代码执行 | 检查沙箱、资源限制、输入输出和文件访问边界 |
| `backend/infra/document/parser/`、`backend/infra/document/ocr/` | 文件解析、远程资源处理 | 防止恶意文件、路径穿越、SSRF、过大文件 |
| `backend/infra/storage/`、`backend/application/upload/` | 对象存储与上传 | 检查 bucket/key、签名 URL、文件类型和大小限制 |
| `backend/infra/rdb/`、`backend/infra/sqlparser/` | SQL 生成/执行 | 检查参数化、白名单、权限和多租户隔离 |
| `backend/conf/model/`、`backend/conf/plugin/` | API Key 与第三方认证 | 不提交真实密钥，优先使用环境变量或 secret |

## 前端安全注意点

- 不在前端包中硬编码 token、secret、内部域名或用户隐私数据。
- 富文本、Markdown、代码块、插件说明、模型输出等展示前要确认 XSS 处理链路。
- OpenAPI、Chat SDK、插件 OAuth 页面相关改动要同步检查鉴权状态、错误提示和跳转 URL。

## 部署安全

- 公网部署前确认 `LISTEN_ADDR`、CORS、注册入口、管理后台、模型配置、对象存储和数据库密码。
- Docker/Helm 默认配置适合本地体验，不应直接视为生产安全基线。
- 新增外部 HTTP 调用、文件抓取、Webhook 或插件调用时，默认按 SSRF 高风险处理。
