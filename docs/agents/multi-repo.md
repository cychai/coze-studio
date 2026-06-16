# 多仓定位与协同

## 当前仓库角色

- 当前仓库远端是 `https://github.com/cychai/coze-studio.git`，本地分支基于 `main`。
- README 指向开源上游 `github.com/coze-dev/coze-studio`，当前仓库更像个人/团队 fork 或工作副本。
- repotalk 对 `github.com/cychai/coze-studio` 返回未收录，并提示相似内部仓库 `code.byted.org/stone/coze-studio`、`code.byted.org/cloud-fe/openstudio`、`code.byted.org/video/studio`；对 `code.byted.org/stone/coze-studio` 的后续查询因默认版本不可用失败。
- 需要人工确认：当前 GitHub fork 与内部候选仓、开源上游仓之间的权威同步关系、默认分支和发布节奏。

## 协同边界

| 关联对象 | 当前作用 | 修改时注意 |
|-|-|-|
| `github.com/coze-dev/coze-studio` | README 中的开源上游项目身份 | 对外贡献、issue、license、安全披露以开源上游约定为准 |
| `code.byted.org/stone/coze-studio` | repotalk 提示的内部相似仓库 | 需要人工确认是否是当前 fork 的内部镜像或历史源 |
| `code.byted.org/cloud-fe/openstudio` | repotalk 提示的前端相关内部仓库 | 不要凭名称直接套用规则，需确认目录与包名是否一致 |
| `code.byted.org/video/studio` | repotalk 提示的相似内部仓库 | 不要把其 PSM、业务名词或运维信息写入当前仓库 |
| `github.com/cloudwego/eino`、`github.com/bytedance/flowgram.ai`、`github.com/cloudwego/hertz` | README 致谢的外部开源依赖生态 | 升级依赖时检查 API 兼容性、license 与生成链路 |

## 发布与分支

飞书代码结构分析描述的协作模式为主干开发：日常变更合入主分支，发布时从主分支选择截止 commit 拉出 `release/vX.Y.Z` 分支，回归后发布。当前仓库是否严格执行该模式需要人工确认；本地开发仍建议从 `main` 拉功能分支，提交前跑最小验证。
