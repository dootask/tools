# @dootask/cli

DooTask 的命令行工具 `doo`（gh 式 CLI）的 npm 分发渠道。既可供人使用，也**面向 AI Agent 设计**——结构化输出、明确退出码、环境变量注入认证、危险操作护栏。

## 安装

```bash
# 全局
npm i -g @dootask/cli
# 或
yarn global add @dootask/cli

# 项目内
npm i @dootask/cli

# 免安装一次性运行
npx @dootask/cli --help
```

npm/yarn 会按 `optionalDependencies` 与 `os`/`cpu` 字段自动只装与当前平台匹配的二进制子包（约 8 MB）。

## 使用

```bash
doo --help
doo auth login --server https://your-dootask.com --email you@example.com
doo task list --project 130
doo app catalog --search 客户管理
```

**认证优先级**：`--token` / `--server` 命令行参数 > `DOO_TOKEN` / `DOO_SERVER` 环境变量 > 配置文件（`doo auth login` 写入 `~/.config/doo/config.json`）。

更完整的命令说明见 [doo CLI 文档](https://github.com/dootask/tools/blob/main/server/go/cmd/doo/README.md)。

---

## For AI Agents

`doo` 适合作为工具交给 LLM Agent。把下面这段贴进 system prompt 即可接入：

```
你可以使用 `doo` 命令行调用 DooTask。约定：
- 认证已通过 DOO_SERVER / DOO_TOKEN 环境变量注入，无需登录。
- 命令都加 --json：stdout 只输出一行 JSON，成功 {"ok":true,"data":...}，失败 {"ok":false,"code":"...","message":"..."}，按 code 判断原因（not_found、permission_denied、auth_required 等）。
- 退出码：0=成功；1=其他错误；2=参数错误；3=未认证；4=需要确认。
- 删除、解散群、撤回消息等危险操作不带 --yes 时不会执行，而是返回 code=needs_confirm 和 confirm.summary（操作摘要）；先把摘要告诉用户，同意后再带 --yes 重发。
- 结果太大时用 --fields 只取需要的字段、--limit 限制条数，或用 --jq 处理；拿不准的写操作先加 --dry-run 预演。
- 用 `doo --help` / `doo <命令> --help` 自查参数，不要臆造。
先运行 `doo user info --json` 确认认证可用。
```

封装成工具时：

- argv 传数组，认证只经环境变量，不要开放 `auth` 子命令。
- 启动时运行一次 `doo meta --json`，拿到全部命令及其风险级别（`read` / `write` / `danger`），据此做只读模式或权限控制；清单里没有的命令按 `write` 处理。
- 收到 `needs_confirm` 时用 `confirm` 字段（摘要、命令、涉及对象）向用户弹确认，确认后带 `--yes` 重跑。

错误码、输出信封的完整说明见 [doo CLI 文档](https://github.com/dootask/tools/blob/main/server/go/cmd/doo/README.md)，生产环境的参考实现见 [DooTask AI 插件](https://github.com/dootask/system-plugins/tree/main/ai)。

### 内置 MCP 服务端

除命令行调用外，`doo` 也内置了 MCP（Model Context Protocol）服务端（17 个读写分离聚合工具，支持按模块过滤）：

```bash
# 本地 stdio 模式（供 Claude Desktop / Cursor 等客户端直连）
doo mcp --stdio --server https://your-dootask.com --token dtp_xxx

# 远程 HTTP/SSE 模式（/mcp 与 /sse，按请求令牌隔离多用户会话）
doo mcp --server https://your-dootask.com --port 7000 --modules task,project,search
```

---

## 平台支持

| 子包 | OS | CPU |
|---|---|---|
| `@dootask/cli-linux-x64` | linux | x64 |
| `@dootask/cli-linux-arm64` | linux | arm64 |
| `@dootask/cli-darwin-x64` | darwin | x64 (Intel Mac) |
| `@dootask/cli-darwin-arm64` | darwin | arm64 (Apple Silicon) |
| `@dootask/cli-win32-x64` | win32 | x64 |

其他平台请从 [源码构建](https://github.com/dootask/tools/tree/main/server/go/cmd/doo)。

## 源码

`doo` 本身用 Go 编写，源码在 [`server/go/cmd/doo/`](../go/cmd/doo)。本 npm 包仅做分发。
