# Kinpage Windows 应用级插件系统设计

**状态**　内置原生插件已支持注册、界面接入和启停。下文的独立安装包、声明式视图协议和发布插件接口仍是设计方案。 [原生工作区](../internal/nativeui/shell.go) · [应用入口](../main.go) · [发布队列](../library_publish_queue.go)

一个插件包可以声明原生工作区页面、操作命令、后台服务和发布扩展点，按需要组合。安装并启用后，插件出现在 Kinpage 的导航或相关业务入口，可以经授权使用站点、草稿等应用能力。页面交给 MyGo 原生渲染，后台任务由桌面应用管理。WebView2 作为需要浏览器能力的页面兜底。

## 宿主结构

```mermaid
flowchart LR
    Package["插件清单、视图和程序"] --> Registry["安装注册、版本与授权"]
    Registry --> Views["MyGo 原生工作区与设置"]
    Registry --> Runner["进程管理与任务调度"]
    Views -->|"页面操作"| Runner
    Runner -->|"进度和结果"| Views
    Runner <-->|"授权请求与业务结果"| API["Kinpage 宿主 API"]
    Domains["编辑器、订阅与发布入口"] -->|"命令、事件、钩子和目标"| Runner
    API --> Library["既有业务接口与资料库"]
```

| 部分 | 职责与接入位置 |
| --- | --- |
| 插件注册与管理 | 解析安装包，保存版本、权限与启用状态。原生「设置 → 插件」负责安装、启停、查看诊断和卸载。 [全局设置](../internal/nativeui/dialogs_tools.go) |
| 视图与命令 | 在左侧导航提供统一的「插件」入口，为获准固定的插件工作区显示独立入口。宿主可以从全局快捷操作、写作台和文章菜单打开插件视图，切换工作区时沿用未保存草稿提示。 [原生导航](../internal/nativeui/nav_rail.go) · [主视图](../internal/nativeui/shell.go) · [写作台](../internal/nativeui/dashboard_view.go) · [文章菜单](../internal/nativeui/menus.go) |
| 进程和任务 | 管理持续运行的服务和单次调用，负责启动、取消、超时、任务恢复及日志。后台工作接入应用退出流程。 [应用生命周期](../main.go) |
| 宿主 API 与业务扩展点 | 通过应用接口抓取文章、读取站点和创建草稿。编辑器、订阅、发布分别定义可用的上下文与事件。触发时机、写入校验和业务结果由对应业务入口处理。 [草稿接口](../library_editor.go) · [订阅接口](../library_subscriptions.go) · [发布插件协议](plugin-system.md) |

## 内置插件准入与迁移顺序

功能有明确的入口、配置和运行资源，且停用后用户仍可正常阅读、编辑、保存和发布，就适合做成可选插件。桌面外壳、资料库、编辑器、草稿保存、发布队列和权限管理由宿主提供。系统必需插件须记录始终启用的理由，发布任务负责展示发布进度和历史结果。只参与发布某一步的能力由站点按发布扩展点启用。 [原生插件注册](../internal/nativeui/plugins.go) · [发布扩展点](plugin-system.md#发布前中后的分工)

1. **注册与默认状态。** 声明稳定、唯一的 `id`、名称、能力说明、入口、默认启用状态和是否必需。可选插件原则上默认关闭。灵感收集箱作为默认可用的工作台功能显式启用。迁移已有功能时沿用用户保存过的选择。
2. **启停与资源。** 从插件设置启停，导航、设置搜索、托盘、快捷键和后台触发都查询同一启用状态。停用时撤下功能入口、停止接收新工作，并关闭该插件持有的窗口、任务或监听服务。已进入宿主持久队列的工作按业务状态取消、收尾或待确认。
3. **数据与权限。** 保留用户配置、成果和必要的执行记录。插件通过宿主提供的接口读写授权范围内的数据，写入校验、凭据和重试语义由业务入口管理。关闭插件和清除其数据是独立操作。
4. **界面与运行时。** 首选 MyGo 原生界面。可信内置能力可在进程内调用宿主服务。需要独立超时、取消和进程清理的后台任务使用受管子进程，例如灵感收集箱的文章抓取。WebView2 仅用于确实依赖浏览器能力的页面。面向外部程序的版本、授权与隔离要求见[清单](#清单)和[运行权限](#运行权限)。
5. **功能验收。** 设计时先走查用户从主入口完成最常用任务的路径。对会保存记录的功能，逐项判断用户是否需要新增、查找与查看、修改、删除或恢复，写明本期范围和暂缓项，并明确操作对已生成成果的影响。用例从实际界面入口出发，检查可见结果，并覆盖适用的失败、取消和重新打开后的状态。
6. **迁移验收。** 验证首次启动、启用、停用、重启、已保存配置和数据的兼容性。覆盖该功能实际使用的所有入口，并验证退出、任务失败或取消时宿主主流程仍可用。

| 候选 | 接入位置与验收重点 |
| --- | --- |
| 桌面宠物 | 优先迁移。复用现有原生浮窗和关闭回调，统一设置、托盘和启动恢复的启用状态，保留保存的位置。 [桌面宠物](../internal/nativeui/desktop_pet.go) |
| 文章朗读 | 注册为阅读器操作。停用时隐藏朗读按钮和播放器，停止正在播放的文章。 [阅读器工具栏](../internal/nativeui/titlebar.go) |
| 写作日历 | 注册为写作台原生组件，使用宿主提供的写作活动数据，停用后其余布局自动收拢。 [写作日历](../internal/nativeui/dashboard_calendar.go) |
| 视频压缩 | 注册为编辑器附件操作。宿主管理附件替换，取消或失败时保留原附件并清理临时输出。 [编辑器附件压缩](../internal/nativeui/editor_video.go) |
| Telegram 同步及 Cloudflare Pages、SSH 部署 | Telegram 可接发布后动作，停用保留同步记录。Cloudflare Pages 和 SSH 可接发布目标，沿用站点配置、固定快照、逐目标结果和重试规则。 [Telegram 同步](../README.md#telegram-文章同步) · [部署适配器](../deployment.go) |
| 本地 API 与手机远程 | 分别迁移为后台服务。先验证停用后停止监听或中继连接、保留配对与配置，并处理已进入共享发布队列的请求。 [应用启动](../main.go) |

## 首个插件「灵感收集箱」

当前实现采用随应用分发的可信原生插件。Kinpage 注册左侧导航和原生视图，通过按调用启动的受管子进程执行插件动作。独立 ZIP 安装、声明式视图渲染和常驻服务仍属于下文的通用宿主设计。

「设置 → 更多设置 → 插件」列出已注册的内置插件，启停设置在重启后保留。灵感收集箱默认启用，停用时宿主撤下入口、关闭视图并取消在途调用。发布任务是系统必需插件，始终启用。 [插件设置](../internal/nativeui/plugin_settings.go)

AI 助手和打赏创作者是默认关闭的内置原生插件。启用后，宿主按注册表恢复对应的设置页，AI 助手同时出现在左侧快捷导航。关闭时，从设置搜索选择插件会定位到开关。两者分别调用应用已有的 AI 服务接口和钱包链接，AI 已保存的服务配置可在重新启用后继续使用。 [AI 助手](../internal/nativeui/plugin_ai.go) · [打赏创作者](../internal/nativeui/plugin_tip.go)

中文导航、工作区和插件设置用「灵感收集箱」，单条记录叫「灵感」。英文导航用 **Ideas**，工作区用 **Idea Inbox**，单条记录叫 **Idea**。文章内部的要点可用 **Key Points**。

1. **查看灵感。** 点击左侧「灵感收集箱」图标直接打开工作区，列表按最近收集顺序排列。选中一条即可查看详情。
2. **随手记录。** 点击工作区顶部的「记录灵感」打开原生弹窗，可以直接写下想法，也可以粘贴第三方文章链接并提交抓取。弹窗关闭后，已入队的抓取继续运行。通过链接收集的灵感保存来源标题、URL、可用的来源信息和正文摘录，用户可据此补上自己的写作方向。文章访问失败或正文不足时保留链接和状态，允许重试或手动补充一段内容。提交已收录的文章链接会打开已有灵感，去重时保留会影响页面内容的查询参数。
3. **写成站点草稿。** 在详情点击「写成草稿」，选择目标站点并确认内容后，Kinpage 保存草稿并打开现有编辑器。初始稿保留写作方向、可编辑提纲和来源链接。成功后，灵感详情显示对应草稿入口，重复提交同一确认返回原草稿。
4. **删除灵感。** 在详情确认后，收集箱按记录 ID 删除该灵感，并刷新当前列表。手写灵感、文章链接和抓取失败的记录都可删除，已保存到站点的草稿会保留。

灵感作为插件自己的持久数据，收集时可跨站点使用。写草稿时才绑定具体站点。首版网页提取面向公开 HTTP(S) 文章，由用户提交链接触发。现有订阅流程提供有界 HTTP 读取的参考，现有转换器可将正文 HTML 转成可读 Markdown。单篇文章的主体提取和宿主抓取入口需实现。详情使用 MyGo 原生阅读组件。 [订阅 HTTP 读取](../internal/feeds/feeds.go) · [HTML 转 Markdown](../internal/nativeui/subscription_markdown.go) · [原生 Markdown 预览](../internal/nativeui/editor.go) · [草稿打开逻辑](../internal/nativeui/app.go)

### 安装、启用和版本

首版通过「设置 → 插件」从本机导入 ZIP 包。根目录包含 `plugin.json`，包内可包含原生视图描述、图标和 Windows 程序。安装按当前 Windows 用户生效。导入时展示来源、插件标识、版本、可用功能与申请的权限，由用户确认启用。发布扩展点还需要在对应站点开启，按站点保存插件顺序、失败策略和目标实例配置。已有站点的外部插件默认关闭。

宿主逐条校验 ZIP 路径，再解包到临时目录，校验大小、文件数、入口、运行平台及清单版本。路径穿越、绝对路径、Windows 重解析点及大小写冲突会使导入失败。校验完成后才发布版本目录和安装记录。失败时清理临时目录。宿主分别保存版本目录、插件数据和调用工作目录，包的来源、摘要与批准记录保存在宿主侧。可执行程序的权限范围见[运行权限](#运行权限)。

同一插件 ID 可保留多个已安装版本，以一个版本作为新调用的默认版本。升级先校验新包和新增权限，再暂停为旧版服务登记新任务，等旧服务任务收尾或由用户处理待确认任务后切换。切换失败可继续启用上一版本。发布单次调用按任务记录使用原版本，安装包保留到相应重试期结束。停用后撤下页面和命令、取消定时触发、撤销宿主 API 访问并停止关联服务。等待执行的发布动作按发布方案中的必需或可选规则处理。卸载时由用户决定是否清理该插件的数据。

### 清单

以下清单示例声明原生工作区、随手记录弹窗和按需启动的后台服务。左侧导航打开工作区，工作区顶部按钮调用记录命令。

```json
{
  "id": "com.example.idea-inbox",
  "version": "1.0.0",
  "protocolVersion": 1,
  "hostApiVersion": 1,
  "views": [
    {
      "id": "inbox",
      "title": "灵感收集箱",
      "slot": "workspace",
      "renderer": "native",
      "pinByDefault": true,
      "layout": "ui/inbox.json"
    },
    {
      "id": "capture",
      "title": "记录灵感",
      "slot": "dialog",
      "renderer": "native",
      "layout": "ui/capture.json"
    }
  ],
  "commands": [
    { "id": "capture-idea", "title": "记录灵感", "viewId": "capture" }
  ],
  "service": {
    "runtime": "windows-exe",
    "entrypoint": "bin/idea-inbox.exe",
    "activation": "onDemand"
  },
  "permissions": ["sites.read", "web.fetchArticle", "drafts.create"]
}
```

- `id` 是稳定插件标识，`version` 是插件包版本。页面、命令和动作标识均在该插件内定义，由宿主按插件 ID 命名和路由。
- `protocolVersion` 约束程序通信消息。使用应用级接口的插件声明 `hostApiVersion`，用于匹配宿主业务接口版本。原生布局文件独立声明 `schemaVersion`。兼容变更使用可选字段，破坏性变更提升对应版本。版本不兼容时在设置中显示原因，保留包供用户切换兼容版本。
- `views`、`service` 和 `commands` 可按功能声明。原生渲染是视图的默认值。静态页面可以用布局中的文本等固定属性渲染。命令通过 `viewId` 打开同一插件的已注册视图，宿主按当前上下文决定是否显示。
- `pinByDefault` 表达工作区首次启用时的导航位置偏好，由宿主在批准启用后应用。用户可调整固定状态，统一的「插件」入口中仍可打开工作区。清单可以用 `settings.fields` 声明[插件设置](#插件设置)。
- 发布专用插件继续使用既有顶层 `entrypoint`、`hooks`、`subscriptions` 和 `publishTargets`。只声明这些字段的清单按发布协议加载。应用级常驻服务使用自己的 `service.entrypoint`，同一包可以同时声明两套入口。 [既有发布清单](plugin-system.md#安装和启用)

## 插件界面

### 插件设置

内置插件可注册自己的 MyGo 原生配置界面。启用后，有配置入口的插件在清单对应行显示「设置」。打开时读取已有配置。保存经插件校验后生效，取消保留此前保存的值。停用时关闭配置界面，重新启用后继续使用已保存的配置。AI 助手通过此入口设置服务地址、模型和 API Key。 [插件清单](../internal/nativeui/plugin_settings.go) · [AI 配置](../internal/nativeui/plugin_ai.go)

通用插件包计划用 `settings.fields` 声明字段标识、类型、默认值、校验和保密要求，由宿主生成原生表单。应用级配置按插件保存，站点级配置按插件和站点保存。插件声明保存后立即生效或在下一次运行时生效，宿主分开保存普通值和凭据。 [运行权限](#运行权限)

### 原生工作区

首版开放插件工作区页面及由宿主生成的设置表单。运行中的插件可接收原生页面操作，返回页面快照、任务状态或业务操作建议。列表、表单、按钮、状态、进度和图表均使用宿主的 MyGo 组件。宿主负责暗色主题、语言切换、键盘焦点、可访问性和布局，插件供应内容、数据和动作标识。现有活动热力图及发布历史可用来核对设计与原生交互。 [活动概览](../internal/nativeui/dashboard_view.go) · [发布历史](../internal/nativeui/publish_tasks.go) · [MyGo 原生组件](https://github.com/egoist/mygo/blob/v0.10.0/docs/ui/README.md)

视图布局的输入限定为注册组件及其属性。以下是 `ui/inbox.json`。状态绑定到 `summary`，灵感列表绑定到 `ideas`，详情绑定到只读原生 Markdown。长列表采用分页，每条灵感有稳定的 `id`。用户选中一条时以 `open-idea` 加载详情，草稿表单从 `selectedIdeaId` 取得当前灵感，站点选项由宿主按权限提供。

```json
{
  "schemaVersion": 1,
  "components": [
    { "id": "summary", "type": "status", "bind": "summary" },
    {
      "id": "ideas",
      "type": "table",
      "bind": "ideas",
      "columns": [{ "key": "title", "label": "灵感" }],
      "onSelect": "open-idea"
    },
    { "id": "detail", "type": "markdown", "bind": "detail" },
    {
      "id": "write",
      "type": "form",
      "rowIdFrom": "selectedIdeaId",
      "fields": [{ "key": "siteId", "type": "site", "label": "目标站点", "required": true }],
      "submit": { "label": "写成草稿", "action": "write-draft" }
    }
  ]
}
```

以下是「记录灵感」弹窗 `ui/capture.json`。手写内容保存后即出现在列表里。提交文章链接会在后台入队，用户可以继续写作。

```json
{
  "schemaVersion": 1,
  "components": [
    {
      "id": "note",
      "type": "form",
      "fields": [{ "key": "text", "type": "text", "label": "你的想法", "required": true }],
      "submit": { "label": "保存灵感", "action": "add-idea" }
    },
    {
      "id": "link",
      "type": "form",
      "fields": [{ "key": "url", "type": "url", "label": "文章链接", "required": true }],
      "submit": { "label": "抓取文章", "action": "capture-link", "execution": "task" }
    }
  ]
}
```

页面打开时，宿主创建 `viewInstanceId`，发送 `view.open` 并获取带 `revision` 的数据快照。状态绑定值使用含 `text` 的对象，表格绑定值是一组带行 ID 的对象，Markdown 绑定值为待渲染文本。布局与快照通过验证后交给 UI 线程渲染。

用户操作时，宿主验证组件声明和页面修订号，涉及站点的操作还要核验站点。普通操作通过 `view.action` 发送，载荷包含 `viewId`、`viewInstanceId`、`revision`、`actionId`、`invocationId` 及适用的 `rowId`、`siteId` 或表单 `input`。普通操作可返回与 `view.open` 相同结构的页面快照。标记为 `execution: "task"` 的动作先持久化任务，再由调度器调用 `task.run`。耗时动作在后台处理，页面保持可导航。

服务用 `view.state` 推送递增修订号的快照。宿主按页面实例、进程会话与修订号接收更新，丢弃过期或已关闭页面的消息。重新打开页面、切换站点或重启服务时，宿主重新建立页面会话并请求快照，任务进度来自已保存状态。服务未就绪、超时、配置无效时在插件页显示原因及重试入口。插件停用后关闭它的工作区，返回宿主页面。

专用编辑器、画布等需求优先扩充可复用原生组件。需要直接编写任意 Go/MyGo 界面的官方模块可随 App 构建，并复用注册、设置与业务接口。独立安装包可使用宿主已发布的组件及视图协议。组件扩展按兼容规则演进。 [MyGo 原生视图](https://github.com/egoist/mygo/blob/v0.10.0/docs/ui/README.md)

### WebView2 兜底

需要在应用内显示第三方提供的可嵌入工具，或必须依赖浏览器 API 的单个页面，可以显式声明 `renderer: "webview"`、包内 `entryPage` 及额外允许的来源 `allowedOrigins`。启用前说明浏览器依赖、导航来源和所需权限。原生布局校验失败时显示原生错误状态。WebView2 的创建只由已批准的网页视图声明触发。

网页视图使用独立的 MyGo `Untrusted` WebView。包内资源通过按插件标识隔离的自定义协议提供，宿主用 `CallerPage` 验证请求对应的页面、来源、插件身份和权限，使用 `EmitPage` 定向回传事件。业务通信限定于宿主定义的方法及消息大小，远程第三方页面仅获得展示所需的导航权限。页面和进程分别管理，销毁视图时撤销页面会话。首版原生验收通过后，再按真实需求实现并验证该兜底路径。 [当前 WebView 封装](../internal/nativeui/webview_host.go) · [MyGo 页面通信](https://github.com/egoist/mygo/blob/v0.10.0/docs/frontend.md#untrusted-pages) · [WebView2 安全指导](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/security)

## 后台服务与运行时

| 方式 | 选型 |
| --- | --- |
| 受管原生 Windows 进程 | 首版默认。示例插件可用 Go 编译为独立 `.exe`，使用标准输入输出交换 UTF-8 JSON。可用于持续同步、定时任务、发布钩子和外部发布目标。结合 Windows Job Object 限制资源并清理进程树。 [发布程序接口](plugin-system.md#外部程序接口) · [现有 Kubo 进程清理](../internal/ipfs/job_windows.go) · [Windows Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects) |
| WebAssembly | 面向陌生第三方时优先验证的后台选项。可用 Go 的 wazero 执行 `.wasm`，宿主按权限提供网络、存储和业务调用，并设置内存与执行时长上限。后台选择 Wasm 时，界面仍通过同一套 MyGo 原生组件渲染。 [wazero 文档](https://wazero.io/docs/) · [运行时配置](https://pkg.go.dev/github.com/tetratelabs/wazero#RuntimeConfig) |
| Windows AppContainer 中的原生进程 | 适用于公开插件确实需要原生依赖的场景。需单独验证文件、网络、凭据和进程隔离，以及安装版和便携版的实际表现。 [AppContainer](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation) |

后台运行时通过应用级宿主接口接入业务。首版实现原生进程的单次调用和持续运行两种模式。采用 Wasm 时复用同一批业务请求、授权和结果语义，执行入口与传输可按运行时适配。插件界面的渲染方式由视图声明决定。

### 启停与恢复

每个已启用插件在一个 Kinpage 会话中最多有一个常驻服务。默认 `onDemand` 在工作区打开、命令触发、已订阅事件到达或定时任务到期时启动。明确配置为 `appStart` 的服务在应用就绪后异步启动。宿主记录定时计划的下次执行时间，与任务入队在同一次写入中更新。应用恢复运行时将错过的触发合并为一次到期任务，同一计划的任务按顺序执行。退出工作区或收进托盘时，任务可继续。完全退出应用时，先取消调度，再在有限宽限期内通知程序结束，最后清理该插件的进程树。 [启动与后台维护](../main.go) · [退出入口](../internal/nativeui/dialogs_article.go)

限额由宿主配置。首版可按 5 秒握手、2 秒退出宽限和单条 256 KiB 的常驻服务消息作为初值，按 Windows 测试数据调整。宿主同时限制并发任务数、单次任务时长和日志保留。挂起、异常退出或协议错误由宿主记为插件故障，按有限次数退避重启，达到上限后在设置中显示故障并支持手动重启。插件进程等待与流式消息在 UI 线程和共享资料锁之外处理。

需要恢复的任务在首次调用前保存插件 ID、版本、站点范围、配置引用、稳定输入和 `invocationId`，记录为「排队」。宿主原子领取任务并更新为「运行中」。后续重试沿用标识和输入，重新核验权限。确定可重试的调用可以退避重试。有外部副作用且回执丢失时按「待确认」处理，支持幂等的调用才使用同一标识自动重试。普通进度可合并，最终结果以持久化记录为准。

### 服务通信

常驻服务使用双向 JSON Lines。宿主启动程序后发送 `hello`，程序用 `ready` 确认插件、版本和 API。握手成功后，双方可以发送带 `requestId` 的 `request`，以匹配的 `result` 回执。事件使用 `event`。宿主请求 ID 使用 `host-` 前缀，服务请求 ID 使用 `svc-` 前缀。插件身份从启动时登记的连接判定。握手声明用于核对。标准错误用于诊断。

```jsonl
{"protocolVersion":1,"type":"hello","hostApiVersion":1,"pluginId":"com.example.idea-inbox","pluginVersion":"1.0.0"}
{"protocolVersion":1,"type":"ready","hostApiVersion":1,"pluginId":"com.example.idea-inbox","pluginVersion":"1.0.0"}
{"protocolVersion":1,"type":"request","requestId":"host-1","method":"view.open","payload":{"viewId":"inbox","viewInstanceId":"view-001"}}
{"protocolVersion":1,"type":"result","requestId":"host-1","status":"ok","payload":{"viewId":"inbox","viewInstanceId":"view-001","revision":1,"data":{"summary":{"text":"收集箱还是空的"},"ideas":[],"detail":"","selectedIdeaId":null}}}
{"protocolVersion":1,"type":"request","requestId":"host-2","method":"task.run","payload":{"taskId":"capture-001","invocationId":"capture-001","actionId":"capture-link","trigger":"manual","input":{"url":"https://example.net/draft-and-edit"}}}
{"protocolVersion":1,"type":"event","event":"task.progress","payload":{"taskId":"capture-001","stage":"fetching"}}
{"protocolVersion":1,"type":"request","requestId":"svc-1","method":"web.fetchArticle","payload":{"invocationId":"capture-001","url":"https://example.net/draft-and-edit"}}
{"protocolVersion":1,"type":"result","requestId":"svc-1","status":"ok","payload":{"sourceUrl":"https://example.net/draft-and-edit","title":"把起草与校对分开","excerpt":"先把想法写下，下一轮再集中校对。"}}
{"protocolVersion":1,"type":"result","requestId":"host-2","status":"ok","payload":{"ideaId":"idea-001"}}
{"protocolVersion":1,"type":"event","event":"view.state","payload":{"viewId":"inbox","viewInstanceId":"view-001","revision":2,"data":{"summary":{"text":"已收录 1 条灵感"},"ideas":[{"id":"idea-001","title":"把起草与校对分开"}],"detail":"","selectedIdeaId":null}}}
```

上例中 `taskId`、`invocationId` 由宿主在抓取动作入队时分配。服务先保存灵感再回执，恢复时用同一任务标识查询已有结果。服务在有活动工作区时推送新列表，重开工作区时返回已保存的列表。随手记使用 `add-idea` 保存表单输入，可在保存完成后关闭弹窗。

定时任务同样使用 `task.run`，`trigger` 为 `schedule`，适用参数来自已保存的计划。取消使用带原 `requestId` 的 `cancel`，程序返回最终 `result`。结果状态可为 `ok`、`error`、`cancelled` 或 `unknown`。宿主根据回执与业务语义记录完成、失败、取消或待确认。失败回执附带可机读的 `error.code` 和可展示的 `error.message`。迟到的回执须验证进程会话与该任务的当前调用。宿主用 `shutdown` 请求退出服务。

## 运行权限

安装、启用和授权是独立状态。宿主 API 只接受登记的插件会话，逐次校验声明权限、用户授权、操作上下文和站点范围。停用或撤权即时影响后续调用。配置、任务状态和日志按插件隔离，站点配置按站点保存。资料库路径、IPNS 私钥和内建发布目标凭据留在宿主，由各业务入口使用。当前权限不足、参数无效和当前版本不兼容使用可区分的错误码。

| 示例权限 | 允许的调用 |
| --- | --- |
| `sites.read` | 按授权站点 ID 请求站点名称及公开元数据。 |
| `drafts.create` | 用户在已授权站点确认创建后，插件按操作的 `invocationId` 提交站点 ID、标题和 Markdown。宿主沿用已有的草稿保存规则，将调用结果和草稿一起写入。相同插件及操作 ID 重试须提交相同输入，并返回同一草稿 ID。 |
| `web.fetchArticle` | 只处理用户在原生表单提交并登记到该 `invocationId` 的公开文章 URL。宿主返回最终来源链接、标题、正文摘录及可用的作者和日期。 |

文章读取限定为公开 HTTP(S) 网页。连接与跳转均核验目标和实际连接地址，资料库所在设备、局域网和保留地址不在授权范围。宿主限制响应体、跳转次数和耗时，按媒体类型提取文章，以清理后的文本和 Markdown 展示内容。日志只记录必要的来源域与诊断。 [OWASP URL 请求防护](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)

以下消息接续工作区示例。用户选中一条灵感，查看详情后选择目标站点。服务处理 `write-draft` 时调用宿主。宿主按已登记的操作核对 `invocationId` 和站点，向用户展示待保存内容，确认后写入草稿。写入完成后，宿主用同次调用返回的站点 ID 和草稿 ID 打开编辑器。

```jsonl
{"protocolVersion":1,"type":"request","requestId":"host-3","method":"view.action","payload":{"viewId":"inbox","viewInstanceId":"view-001","revision":2,"actionId":"open-idea","invocationId":"action-001","rowId":"idea-001"}}
{"protocolVersion":1,"type":"result","requestId":"host-3","status":"ok","payload":{"viewId":"inbox","viewInstanceId":"view-001","revision":3,"data":{"summary":{"text":"已收录 1 条灵感"},"ideas":[{"id":"idea-001","title":"把起草与校对分开"}],"detail":"先把想法写下，下一轮再集中校对。\n\n[查看原文](https://example.net/draft-and-edit)","selectedIdeaId":"idea-001"}}}
{"protocolVersion":1,"type":"request","requestId":"host-4","method":"view.action","payload":{"viewId":"inbox","viewInstanceId":"view-001","revision":3,"actionId":"write-draft","invocationId":"action-002","rowId":"idea-001","siteId":"site-001"}}
{"protocolVersion":1,"type":"request","requestId":"svc-2","method":"drafts.create","payload":{"invocationId":"action-002","siteId":"site-001","title":"我的起草与校对流程","markdown":"## 写作角度\n\n我在哪些时候边写边改？分两轮会有什么变化？\n\n## 提纲\n\n- 记录一次自己的写作过程\n- 比较两种安排\n\n## 来源\n\n[把起草与校对分开](https://example.net/draft-and-edit)"}}
{"protocolVersion":1,"type":"result","requestId":"svc-2","status":"ok","payload":{"draftId":"draft-001","siteId":"site-001"}}
{"protocolVersion":1,"type":"result","requestId":"host-4","status":"ok","payload":{"draftId":"draft-001","siteId":"site-001"}}
```

服务请求由独立的消息读取循环分发。宿主等待一个 `view.action` 回执时仍可处理服务发来的授权请求。每条请求使用各自的截止时间。对于需用户确认的操作，截止时间覆盖交互所需时间，超时后由宿主撤销尚未执行的确认。

首版 `.exe` 面向官方或来源明确、由用户确认信任的插件。普通 Windows 进程继承当前用户的访问权限。上述权限约束宿主 API，独立进程和 Job Object 提供故障与生命周期管理。宿主为进程提供独立工作目录和最小运行环境。面向陌生来源开放前，需要验证 Wasm 或 AppContainer 的实际隔离，包含文件和网络的默认拒绝、按项授权、资源上限与异常回收。 [现有执行权限说明](plugin-system.md#执行权限) · [AppContainer 隔离](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation)

插件配置中的普通值和凭据分开保存。宿主只向获准的服务调用或目标实例交付需要的凭据。任务和日志记录凭据引用、执行状态和筛选后的诊断。设置页展示安装来源、启用与授权范围、最近运行、错误码和耗时，可定位到对应插件任务。

## 现有发布插件接入

发布流程作为应用级宿主的一个业务接入方。应用宿主负责识别清单、选取版本、授权、启动进程和记录诊断。发布队列持有站点配置、本次快照、逐目标结果、任务完成条件和可重试记录。既有发布专用清单、消息样式和策略定义见 [发布插件方案](plugin-system.md)。

| 接入点 | 接入位置与结果 |
| --- | --- |
| `pre-publish` | 本地站点与导入站点暂存完成后汇合，释放暂存锁再启动外部程序。每个前置插件拿到与构建缓存分离的独立输入副本及输出目录。宿主校验产物后合入站点，固定待发布快照。必需插件失败时在上传前阻断，可选插件按站点策略告警继续。 [发布准备](../library_publish.go) · [构建缓存](../internal/buildcache/cache.go) |
| `publish.progress` | 把现有阶段回调、队列核验进度及目标进度映射为只读事件。沿用每任务的订阅程序和 `taskId`、`streamId`、`sequence`。重连先发最新状态，有界队列合并中间更新。慢订阅与退出单独处理，发布继续执行。 [阶段回调](../internal/publisher/stage.go) · [进度协议](plugin-system.md#订阅只读进度) |
| 自定义发布目标 | 按清单注册目标类型，并从声明字段生成原生配置表单，用户可添加多个目标实例。宿主给实例分配独立 `targetId`，各目标使用同一 `snapshotId` 对应的站点版本。自定义目标由受管进程上传并返回进度、回执及适用的 HTTPS 地址。宿主保存单个目标的成功、失败、取消或结果待确认，目标重试复用原快照。 [内建目标](../deployment.go) · [目标协议](plugin-system.md#接入自定义发布目标) |
| `post-publish` | 发布队列按照成功目标和适用核验判定任务完成。启用 KinPin 托管核验且本次有 CID 时，等待此次 CID 核验通过。队列在保存首次 `completed` 的同一次写入登记后置动作。后台执行使用已保存的结果，动作可单独恢复和重试。 [核验与完成](../library_publish_queue.go) · [发布任务写入](../internal/store/publish_tasks.go) |

当前暂存目录会在发布调用结束时清理，内建部署执行位于发布流程的锁范围内。接入自定义目标时，先在宿主控制下固定可重用快照和配置引用，再在共享资料锁之外执行插件，完成后由宿主校验并持久化回执。快照保留到相应目标的重试期结束。发布队列继续串行处理站点进度，旧任务的目标重试遇到该目标已接收的更新版本时标记为已被取代。自定义目标单独成功应能满足发布条件，混合目标保留部分失败的记录。 [发布执行](../library_publish.go) · [目标汇总](../library_publish_queue.go) · [中断与重试](plugin-system.md#中断重试和重复执行)

首个接入范围覆盖进入同一站点发布队列的 Windows 界面、配对手机和本地 API 请求。桌面应用执行插件，手机与 API 按共享任务接口读取状态。插件使用的版本、配置、顺序和目标实例在任务首次准备时固定。需要展示多任务的原生插件页面可经授权读取发布任务快照。常驻服务可在 `service.events` 声明同名的 `publish.progress` 事件，由宿主按站点授权投递，使用相同的进度字段和尽力投递规则。可靠的成功通知使用持久化的后置动作。 [API 接线](../library_tools.go) · [手机协同发布](mobile-publish-tasks.md) · [发布清单与任务配置](plugin-system.md#安装和启用)

## 实施顺序

1. **应用级宿主与原生工作台。** 实现本地导入、注册、启停、应用级权限、原生视图和服务协议。用灵感收集箱验证左侧导航、工作区内记录灵感、后台抓取、原生列表详情和创建站点草稿。先用可控的 HTML 样例验证，再做公开文章兼容验收。
2. **发布流程接入。** 使用现有发布清单样例验证前置钩子、只读进度、单独目标和后置恢复。补齐发布快照保留、目标局部重试及后置动作原子登记。走实际桌面、手机和本地 API 入口验证共享结果。
3. **更多扩展能力。** 按场景增加原生组件及宿主 API。确有浏览器依赖的页面按单页验证 WebView2 兜底。面向第三方开放前独立验证后台隔离。

## 验收

| 场景 | 通过条件 |
| --- | --- |
| 安装和兼容 | 加载兼容包后出现插件页、设置及适用菜单。校验失败的安装不产生可启动入口。只含发布字段的清单仍可验证、按站点启用。 |
| 升级和停用 | 旧版发布任务可按登记版本恢复，新增权限需要确认。升级失败可继续使用原版本，停用后任务与视图遵循各自的停用规则。 |
| 导航和随手记录 | 点击左侧「灵感收集箱」直接打开工作区。用顶部按钮打开原生记录弹窗，关闭后回到列表。编辑草稿时从左侧切换会沿用未保存修改的确认流程。 |
| 内置插件启停 | AI 助手和打赏创作者默认关闭，设置搜索可定位到插件开关。启用后可使用各自的设置页，退出重开后沿用启停设置。 |
| 插件个性化设置 | 启用 AI 助手后可从插件清单打开设置并看到已保存的服务地址和模型。取消保留原配置，保存后可重新打开验证。停用后收起入口并关闭设置界面，重新启用后加载此前保存的配置。 |
| 原生集成 | MyGo 渲染灵感列表、原生 Markdown 详情、目标站点表单和操作。切换主题、键盘操作和高 DPI 下行为可用。过期消息不会应用到其他页面实例。 |
| 灵感和草稿 | 随手记保存后可立即查看。公开文章链接收录后有可读摘录及来源。重复链接复用已有记录。无法抓取时能保留链接并补充内容。选择一条灵感和目标站点后，能保存并在现有编辑器打开草稿。 |
| 灵感记录维护 | 从详情删除随手记、文章链接或抓取失败的记录。取消确认保留记录。确认后只移除选中的灵感，重新打开后列表仍正确，已保存的站点草稿仍可打开。 |
| 后台生命周期 | 关闭「记录灵感」弹窗或收进托盘后，已入队抓取继续执行。重开工作区可看到最新状态。停用后撤下入口、停止调度与进程，应用退出后无关联进程残留。 |
| 故障与恢复 | 进程无回执、超时、退出和应用重启时，主界面可继续操作。持久化任务能够恢复，回执不明的外部操作保留待确认状态。 |
| 授权 | 拒绝未授权站点读取、撤权后的新调用和来自其他插件会话的操作。同一个经用户确认的存草稿触发重试时只产生一份草稿。 |
| 发布前与进度 | 本地站点和导入站点均能跑前置插件。必需检查失败时保留上一版公开站点。慢订阅和断开重连场景下，任务正常执行且最新状态可读取。 |
| 目标与后置动作 | 仅自定义目标、混合目标与部分失败均有逐目标结果。失败的目标可使用原快照重试。配置 KinPin 时，只有本次 CID 核验成功才登记后置动作。重启后只恢复该动作。 |
| 共享发布入口 | Windows、手机和本地 API 发起的共享队列任务使用对应站点的插件配置，任务状态和适用的托管结果一致。 |
| WebView2 兜底 | 启用明确声明的网页视图时，验证导航范围、页面身份及停用销毁。原生视图加载错误时显示原生错误状态。 |

实现后从 `windows/` 运行 `bun run check`，并按上表保存 Windows 实机证据。根据引入的依赖运行 `bun run security:check`。涉及公开发布、真实模板或外部目标的验收，记录实际配置和执行范围。 [仓库检查指引](../../docs/git-workflow.md) · [发布插件验收](plugin-system.md#实施与验收)
