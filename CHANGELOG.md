# Changelog

DooTask Tools 仓库的版本变更记录。包含前端工具库 `@dootask/tools`、命令行 `@dootask/cli`（含 doo 二进制）、Python SDK `dootask-tools`、Node SDK 与 Go SDK，统一版本号发布。

## [3.6.0]

`doo mcp` 新增已安装应用调用模块（`app`），支持 AI 通过渐进式发现与读写分离工具安全调用已安装的 DooTask 应用能力。

### Features

- `doo mcp` 新增 `app` 模块（共 9 个模块、17 个读写分离聚合工具），支持通过 `--modules` 或 `?modules=` 按需启用
- 新增只读工具 `query_app`：支持列出已安装且声明 OpenAPI 的应用（`list_apps`）、按关键词/标签/方法检索应用指令（`list_commands`）、查看指令参数定义（`get_command`）以及执行只读查询指令（`call`，自动拦截非 `GET`/`HEAD` 操作）
- 新增写入工具 `manage_app`：支持执行已声明的应用写操作指令并传入结构化 JSON 请求体，禁用 `raw` 任意路径代理，并对超长输出按 UTF-8 字符边界安全截断

## [3.5.1]

修复 `doo mcp` 内置 MCP 服务端在更新项目标签、更新自定义字段和设置消息待办提醒时的参数透传问题。

### Bug Fixes

- 修复 `manage_project(action="update_tag")` 漏传 `project_id` 导致修改项目标签报参数错误的问题，并在仅修改名称或颜色时自动回填原值
- 修复 `manage_task_fields(action="update")` 未保留原字段类型与配置导致更新自定义字段失败的问题，改为先读取原字段再合并覆盖保存
- 修复 `manage_message(action="remind_todo")` 参数名错误及未传目标成员的问题，修正为 `remind_at` 并支持省略 `target_user_ids` 时默认提醒当前用户

## [3.5.0]

`doo` 命令行新增内置 MCP（Model Context Protocol）服务端，AI 客户端可直接通过 HTTP/SSE 或 stdio 接入 DooTask。

### Features

- `doo` 新增 `doo mcp` 命令，内置 MCP 服务端，同时支持 Streamable HTTP（`/mcp`）、Legacy SSE（`/sse`）远程接入与本地 `--stdio` 直连模式
- 提供 15 个读写分离的聚合工具，覆盖搜索、项目、任务、自定义字段、对话、消息、文件与汇报 8 个模块，支持通过 `--modules` 或请求参数 `?modules=` 按需启用指定模块
- HTTP 模式按请求令牌隔离会话状态，支持多用户并发访问，并可通过 `--health-port` 与 `--guide-dir` 挂载健康检查与指南页

## [3.4.0]

`doo` 命令行新增全格式文件深度读写与 OnlyOffice 原地协同命令，并全面支持任务自定义字段管理与任务跨项目移动。

### Features

- `doo` 新增任务自定义字段全套管理命令（`doo field`），同时扩展 `doo task` 支持读写自定义字段、按字段筛选任务及跨项目移动任务
- `doo` 新增全格式深度文件读写命令（`doo file read/write/patch/undo`），支持按大纲与局部 Patch 精准编辑文档并附带各类文件操作说明
- `doo` 新增 `doo page office-exec` 命令，支持在在线 OnlyOffice 协同会话中原地执行编辑、排版、图表、条件格式、筛选排序、数据透视表、PPT 进阶操作及沙箱宏
- 扩展 `doo page context`，支持采集可见正文参数并与活跃编辑器实时联动

### Documentation

- 更新根 README 安装与升级说明至 3.x，补充从 2.x 升级指南与 `doo` 输出格式变化说明

## [3.3.0]

`doo.dialog` 补上了几种常用弹窗：带复选框的确认框、输入框，确认按钮还能按危险程度配色。

### Features

- 新增 `dialog.confirmCheck(options)`：确认框里带一个复选框（比如"同时删除应用数据"），返回 `{confirmed, checked}`；用户取消时 `checked` 恒为 `false`，不用自己再判断一遍。需要 DooTask 主程序支持，可以先用 `isSupported("dialog.confirmCheck")` 判断
- 新增 `dialog.input(options?)`：输入弹窗，确定返回输入内容、取消返回 `null`；支持多行输入、字数上限、数字键盘、默认值、按钮文案与配色，打开时默认聚焦输入框。需要 DooTask 主程序支持，可以先用 `isSupported("dialog.input")` 判断
- 所有 `dialog.*` 弹窗新增 `okType`（`primary` / `danger` / `warning`），"删除"这类确认按钮直接用危险色，不必只靠文案暗示风险

### Documentation

- 说明 `DialogOptions.content` 支持 `\n` 换行；补充 `dialog.confirmCheck`、`dialog.input`、`DialogOptions.okType` 的类型定义与用法示例，示例页新增两个按钮可直接试用

## [3.2.0]

`onNativeBack` 回调会说明返回从哪来，可以只让电脑上的 Esc 关弹层、不退页面。

### Features

- `onNativeBack(cb, options?)` 的 `cb` 现在收到 `{source}`：`"escape"` 是电脑上按 Esc，`"back"` 是返回键、侧滑、导航栏返回、手机浏览器返回；旧版 DooTask 不区分，一律 `"back"`。原有不接收参数的写法照常可用

## [3.1.0]

前端工具库新增 `openUserCard`，可以直接打开某个用户的卡片。

### Features

- 新增 `openUserCard(userid)`：打开用户卡片（资料、发消息等）。需要 DooTask 主程序支持，可以先用 `isSupported("openUserCard")` 判断

## [3.0.0]

`doo` 命令行按机器调用规范输出：统一的 JSON 结果、错误码和命令风险级别，危险操作返回确认信息由调用方弹确认，适合交给 AI 调用。

### Breaking Changes

- `doo --json` 的输出改为信封：成功 `{"ok":true,"data":...,"message":...}`，失败 `{"ok":false,"code":"...","message":"..."}`，失败信息也在 stdout（此前成功时直接输出数据、失败时写 stderr）。直接解析旧格式的脚本需要改为读 `data`
- 危险操作在 `--json` 或非交互环境下未带 `--yes` 时返回 `needs_confirm`（退出码 4），附 `confirm`（摘要、命令、风险级别、涉及对象）；此前是报错退出
- 新增退出码 2（参数错误）、4（需要确认），0 / 1 / 3 含义不变

### Features

- 新增 `doo meta`：输出机器可读的命令清单（命令、用法、参数、风险级别）
- 每个命令标注风险级别 `read` / `write` / `danger`；发请求前统一校验，危险命令漏写确认时也会拦下
- 新增全局参数 `--dry-run`（预演写操作，不执行）、`--fields`（只取指定字段）、`--limit`（限制列表条数）、`--jq`（内置 jq 处理输出）
- 错误码固定清单：`invalid_args`、`auth_required`、`permission_denied`、`not_found`、`needs_confirm`、`api_error`、`server_error`、`network_error`、`timeout`、`cancelled`、`error`
- Go SDK：请求失败返回 `APIError` / `HTTPError` / `TransportError`，可用 `errors.As` 区分，`Error()` 文本与之前一致

### Documentation

- `@dootask/cli` README 的「For AI Agents」按新输出格式更新：信封、错误码、退出码、`needs_confirm` 确认流程、`doo meta` 做权限控制，参考实现改为指向 AI 插件目录

## [2.3.1]

应用里按 Esc 现在会交给 DooTask 处理，和焦点在 DooTask 时按 Esc 一致。

### Bug Fixes

- 握手后，应用里没处理的 Esc 转发给 DooTask：DooTask 没开弹窗时交给最上面的应用，登记了 `onNativeBack` 就触发返回，窗口里没登记时离开。输入框 / 可编辑区域里、输入法组字中、带 Alt/Ctrl/Meta/Shift、应用自己 `preventDefault` 或 `stopPropagation` 的不转；旧版 DooTask 没有该接口时自动忽略

## [2.3.0]

前端工具库 `onNativeBack` 支持控制侧滑返回指示器，返回的默认语义统一为「离开」。

### Features

- `onNativeBack(cb, options?)` 新增 `options.indicator`（默认 `true`）：侧滑返回时是否跟手画返回指示器（iOS App、手机浏览器；Android 由系统绘制），多次登记以最后登记的为准。返回的默认行为随之明确为「离开应用（转到后台，状态保留）」，并补充电脑窗口里按 Esc 也算返回

### Documentation

- `onBeforeClose` 说明澄清：离开（胶囊 ×、返回）不会询问；后台应用过多需要挤掉最早的时也会询问，但被拦住时不弹确认框，只保留原应用

## [2.2.0]

前端工具库新增 `setCapsulePosition`，沉浸式页面可以临时移动胶囊。

### Features

- 新增 `setCapsulePosition({top, right} | null)`：进到子页面、打开抽屉时把胶囊移到别处（有过渡动画），缺的一边用默认位置，`null` 恢复默认，返回实际位置；超出页面时贴边，换打开方式、转屏、重新加载后自动恢复默认。需要 DooTask 主程序支持，可以先用 `isSupported("setCapsulePosition")` 判断

## [2.1.0]

前端工具库新增 `selectImage`，可直接从 DooTask 的图片空间选图。

### Features

- 新增 `selectImage({width, height, crop})`：打开 DooTask 的图片空间选一张图片（点选上传过的，或上传新图片，上传时按给的尺寸缩放、`crop` 为 `true` 时裁满），返回 `{url, path}`，用户关掉时抛 `cancelled`。需要 DooTask 主程序支持，可以先用 `isSupported("selectImage")` 判断

## [2.0.0]

前端工具库按新的应用通信协议（第 2 版）重写，不兼容 1.x；服务端 SDK 支持应用令牌。需要 DooTask 主程序支持协议第 2 版。

### Breaking Changes

- 不再依赖 micro-app：应用的窗口页面都在 iframe 里打开，通过 `postMessage` 和 DooTask 握手（`hello` / `welcome`），1.x 的 `window.microApp`、`methodTryParent`、`getAppData` 等全部移除
- 接口重新设计，见 README「API 文档」：调用类接口返回 Promise，登记类接口（`on*`）返回取消函数；`popoutWindow` → `popout`，`closeApp` → `close`，`interceptBack` → `onBeforeClose`，`requestAPI` → `request`（返回接口的 `data`，只能调用应用 `permissions` 里声明过的接口），`selectUsers` 参数改为 `selected` 并返回 `{users, groups}`；移除 `isMicroApp`、`isElectron`、`isEEUIApp` 等环境探测函数，改用 `ready()` / `getEnv()` / `isSupported()`；窗口里不再需要 `nextZIndex`（只在扩展里提供）
- 不再提供用户登录令牌：应用调用自己的后端时用 `getAppToken()` 取应用令牌，放在 `Authorization: Bearer` 里
- 调用失败统一抛 `DooTaskError`（带 `code`）

### Features

- 新增窗口相关接口：`getPresentation` / `onPresentationChange`、`getCapsuleRect` / `onCapsuleChange`、`setCapsuleMenus` / `onCapsuleMenu`、`openWindow`、`openApp`
- 外部打开的页面也能用工具库：桌面客户端、App 里由客户端注入通道（`electron` / `app`），浏览器里取走地址上的启动码（`dootask_launch`），经隐藏的 DooTask 桥接页换取应用令牌（`bridge`）
- 主题、语言、安全距离握手时就带过来，`getTheme` 等直接返回，变化时通过 `onThemeChange` 等通知
- Go / Node / Python 三端 SDK：`token` 传应用令牌（`dta_` 开头）时用 `Authorization: Bearer` 发送，应用后端可以直接拿页面请求里的应用令牌调用主程序接口；个人访问令牌（`dtp_` 开头）同样用 `Authorization: Bearer` 发送

## [1.3.6]

`doo` 命令行文件操作补齐增删改与历史版本能力。

### Features

- `doo file` 补齐文件 CRUD：新增 `create`（新建文件/文件夹，`--type` 指定类型）、`save`（保存文本内容，支持 `--content` 直传或 `--file` 从本地文件读取）、`rename`（重命名）、`delete`（可批量删除）、`history`（查看文件内容的修改历史）、`restore`（恢复到指定历史版本）。此前 `file` 仅支持 list/search/view/fetch，现覆盖完整文件生命周期；`delete`/`restore` 等写操作带 `--yes` 确认护栏，非交互环境不加则拒绝执行

### Documentation

- `@dootask/cli` 新增独立 README 的「For AI Agents」章节：提供可直接粘贴进 system prompt 的接入片段（环境变量认证、`--json` 机器可读输出、退出码约定、危险操作 `--yes`），方便把 `doo` 作为工具交给 LLM Agent 调用；同步更新命令一览中 `file` 的子命令列表

## [1.3.5]

Go / Node / Python 三端 SDK 新增设置应用菜单角标能力。

### Features

- 三端 SDK 新增 `setAppBadge`：通过 `POST /api/apps/badge/set` 设置应用在 DooTask 菜单上的角标。以 `appid + secret`（默认读取环境变量 `APP_ID` / `APP_SECRET`，也可在构造时覆盖）鉴权；`userid` 支持单个或数组、`count`（数字角标）/ `dot`（小红点）/ `menu_key`（指定菜单项）均为可选。每次调用为绝对覆盖、幂等，方便从插件后端主动提醒用户。三端 README 同步补充用法

## [1.3.4]

`doo` 命令行新增「调用应用自定义指令」能力。

### Features

- 新增 `doo app call <应用ID> [指令]`：基于应用暴露的 OpenAPI/Swagger 规范，直接调用插件自己的后端接口。无指令时列出该应用全部可用指令；`--describe` 查看某指令的参数；`K=V`（或 `--arg K=V`）传参、`--data '<json>'` 传完整请求体、`--raw <METHOD> <path>` 调用未在规范中声明的端点、`--refresh` 跳过规范缓存。调用经 AppStore 内网代理到应用容器，自动透传当前用户身份、由应用后端自鉴权，无需关心容器地址、端口与鉴权细节

### Miscellaneous

- 构建产物语法目标从 ES5 升级到 ES2017：`@dootask/tools` 不再向下转译为 ES5，贴合 Electron 与现代浏览器运行环境，同时规避 TypeScript 7.0 对 ES5 target 的弃用警告（如需兼容老旧引擎请自行转译）

## [1.3.3]

`doo` 命令行支持上传本地应用压缩包。

### Features

- 新增 `doo app upload <压缩包路径>`：把本地应用压缩包（`.zip` / `.tar.gz`）上传导入应用市场，等同网页的「上传本地应用」。仅做导入与合规校验、不自动部署，导入成功后用 `doo app install <ID>` 安装；`--appid` 留空时按文件名自动识别应用 ID（去掉结尾版本段与扩展名，如 `myapp-1.0.0.tar.gz` → `myapp`），文件名与目标 ID 不一致时可显式指定

## [1.3.2]

`doo` 命令行补齐「应用升级」查询能力。

### Features

- 新增 `doo app updates`：一条命令列出**已安装且有新版本可升级**的应用（含 community 应用），输出应用 ID、名称、当前已装版本与可升级到的最新版本。与网页应用市场的「可升级」标记同源——此前只有 `doo app list` 查看已装版本，无法判断哪些应用有新版可升，现在「有哪些应用可以更新」可直接得到答案

## [1.3.1]

`doo` 命令行围绕「消息处理、任务看板流转、工作报告 AI」补齐三条完整操作闭环，并修复一批接口参数错配问题；Go / Node / Python 三端 SDK 同步更新。

### Features

- 消息处理闭环：新增 `doo dialog inbox`（发现列表外仍有未读/待办的对话）、`doo dialog unread`（查看对话未读与提及统计）、`doo dialog read`（将对话标记为已读，可只标记某消息及之后）、`doo dialog mytodo`（列出我未完成的待办）、`doo message todolist`（列出消息的待办记录）与 `doo message todo-remind`（设置/取消待办提醒时间），让「找到待办 → 处理 → 标记完成」可在命令行一站完成
- 任务看板流转闭环：新增 `doo flow list`（查看项目工作流及各状态）、`doo task move`（跨项目/看板列移动任务或推进工作流状态）、`doo tag` 任务标签增删改查；`doo task update` 扩展 `--tag` / `--flow` / `--visibility`，支持直接为任务设置标签、工作流状态与可见性
- 工作报告 AI 闭环：新增 `doo report unread`（我收到的未读报告总数）、`doo report analyze`（将 AI 分析结果写回报告）、`doo report share`（把报告以分享链接发送到对话或成员）
- 任务对象新增 `task_tag` 标签字段，Go / Node / Python 三端 SDK 的 `ProjectTask` 同步暴露，便于读取任务已绑定的标签

### Bug Fixes

- 修复用户搜索按关键词（如「老李」）搜不到结果的问题：接口参数由 `keyword` 修正为后端实际期望的 `keys[key]`；工作报告列表的类型/状态/关键词筛选同样修正
- 修复消息搜索与「标记待办完成」：消息搜索改用正确的 `/api/search/message` 接口，完成待办按待办记录 ID（来自 `message todolist`）提交
- 修复文件搜索与查看：搜索关键词参数、文件详情的文本内容参数修正，`doo file view --content` 可正确返回文本内容
- 三端 SDK 请求统一补发 Version 头，修复后端接口版本校验失败的问题

### Documentation

- 同步 Go / Node / Python 三端 README 与示例：补充消息搜索、待办列表与完成待办等用法

## [1.3.0]

首次三包（`@dootask/tools` / `@dootask/cli` / `dootask-tools`）统一版本号发布，并接入 GitHub Actions 自动发布流程。

### Features

- 新增 `doo` 命令行工具：DooTask 的 gh 式 CLI，覆盖任务/项目/对话/消息/页面操作等常用操作，作为独立 npm 包 `@dootask/cli` 发布，支持 Linux/macOS/Windows × x64/arm64 五平台原生二进制
- `doo app` 命令：管理应用插件（AppStore），支持参数定义、必填校验、资源限额、sticky 等完整能力；`doo app catalog` 支持 `--search` 关键词模糊匹配 id / name / description / tags
- 新增 Node 版 `DooTaskClient` 与类型定义，与 Go、Python 三端 SDK 对齐方法命名与返回结构
- 新增 `callExtraEmitter` 方法，用于跨 micro-app 调用 `emitter.emit`
- 新增 `focusParentWindowIfIframe` 函数，便于在 iframe 场景中将焦点切回父窗口；`selectUsers` 等弹层流程已使用
- 新增微应用胶囊（capsule）配置能力
- 接入自动发布流程：GitHub Actions 一键完成 npm（`@dootask/tools` + `@dootask/cli` 主包与 5 个平台子包）、PyPI（`dootask-tools`）、GitHub Release（doo 五平台二进制）的统一发布

### Bug Fixes

- `doo app` 请求自动带上 Version 头，修复后端 `require_version` 校验失败的问题
- 调整 `MicroAppProps` 接口字段 `urlType` 为更通用的 `type`，并同步更新 `isIframe` 的引用

### Documentation

- 同步 `doo app` 命令文档：fields / --search / --param / sticky / 资源限额等参数完整说明
- 补充 `DooTaskClient` 客户端默认服务地址为 `http://nginx` 的说明
