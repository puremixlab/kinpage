# Kinpage Windows 插件系统方案

**状态**　设计提案。本文定义 Windows 本地插件在发布前、中、后的接入方式，接口与运行行为待实现和联调。

插件是用户安装的外部程序。钩子是 Kinpage 在业务流程中公开的触发点。用户在「设置 → 插件」查看插件来源、版本和支持的钩子，再在具体站点启用。插件可以参与发布前检查、观察发布进度、将站点交给自定义发布目标，以及在发布成功后通知外部系统。

应用级宿主、原生插件界面和常驻后台服务见 [应用级插件系统设计](application-plugin-system.md)。

## 发布前、中、后的分工

| 阶段与接入点 | 可以接入什么 | 对发布结果的影响 |
| --- | --- | --- |
| 发布前 · `pre-publish` | 站点暂存目录生成后、上传前，检查内链、校验内容或生成搜索索引等附加资源。 | 站点可设置「告警继续」或「阻止发布」。阻止时保留上一版公开站点，发布任务显示插件错误。 |
| 发布中 · `publish.progress` | 订阅准备、上传、核验和完成状态，接入进度展示或外部监控。 | 只读。订阅者退出、处理慢或超时，仅影响它收到的进度。 |
| 发布中 · 自定义发布目标 | 接收前置插件处理完的站点快照，上传到自建服务器、对象存储或其他托管服务，并报告进度和最终回执。 | 自定义目标的结果与内建目标一起汇总。 |
| 发布后 · `post-publish` | 发布任务进入 `completed` 并保存结果后，在后台发送通知、更新索引或启动备份。 | 插件执行状态单独记录。重试只执行该插件动作，沿用本次发布结果。 |

现有队列把「目标发布成功」和「KinPin 已核验本次 CID」分开记录。需要托管核验的任务继续以同一 CID 核验通过为完成条件。后置通知由完成后的结果触发，使用本次任务保存的公开地址和 CID。 [发布队列](../library_publish_queue.go) · [手机协同发布](mobile-publish-tasks.md)

```mermaid
flowchart TD
    Stage["生成站点暂存目录"] --> Pre["pre-publish 校验及生成附加资源"]
    Pre --> Snapshot["固定本次待发布快照"]
    Snapshot --> BuiltIn["内建发布目标"]
    Snapshot --> Custom["自定义发布目标"]
    BuiltIn --> Commit["汇总结果、执行适用核验并保存"]
    Custom --> Commit
    Commit --> Post["成功后在后台执行 post-publish"]
    Snapshot -.-> Progress["publish.progress 只读事件"]
    Custom -.-> Progress
    Commit -.-> Progress
```

这些接入点覆盖 Windows 界面、手机协同和已接入队列的本地 API 发布任务。前置钩子在两种站点暂存路径汇合后调用，等暂存锁释放再启动外部程序。通过前置检查后，Kinpage 固定本次待发布快照，将它交给各目标并负责调度、取消、核验和结果汇总。后续可为备份、导出等业务增加钩子，并为每个钩子明确触发条件、数据范围与失败处理。 [站点发布流程](../library_publish.go) · [本地 API 接线](../library_tools.go)

## 安装和启用

首版插件包包含一个 Windows 可执行文件及 `plugin.json`。清单声明插件标识、插件版本、协议版本、入口，以及支持的钩子、订阅或目标类型。宿主按安装目录解析入口。已有站点默认不开启外部插件，站点设置保存启用顺序、运行超时和前置失败处理。未安装或不兼容的插件在设置中显示原因，站点可以选择适用版本。

```json
{
  "id": "com.example.search-index",
  "version": "1.0.0",
  "protocolVersion": 1,
  "entrypoint": "search-index.exe",
  "hooks": ["pre-publish"],
  "subscriptions": ["publish.progress"]
}
```

发布任务首次准备时记录选中的插件版本、配置和顺序，以及启用的发布目标实例。恢复任务使用这份记录。站点停用插件后，已登记但未运行的可选前置和后置动作标记为跳过。已登记的必需前置动作若无法执行，当前发布任务在上传前报告缺失或停用。新任务采用新的启用设置。后续新增可选字段可以沿用同一协议版本，破坏兼容性的变更应提高 `protocolVersion`。

## 外部程序接口

Kinpage 直接启动外部程序，首条标准输入消息的 `type` 区分前后钩子、进度事件和发布目标。`pre-publish` 与 `post-publish` 沿用一问一答的方式。宿主发送一条 UTF-8 JSON 请求，插件以退出码 `0` 通过标准输出返回一条 JSON 结果。进度订阅和发布目标使用逐行 JSON 消息。诊断信息写标准错误，宿主限制等待时间和输出大小。以下路径和 ID 均为示例。

```json
{
  "protocolVersion": 1,
  "type": "hook",
  "hook": "pre-publish",
  "taskId": "task-001",
  "siteId": "site-001",
  "invocationId": "task-001:pre-publish:com.example.search-index",
  "payload": {
    "inputDir": "C:/PluginWork/task-001/input",
    "outputDir": "C:/PluginWork/task-001/output"
  }
}
```

```json
{
  "protocolVersion": 1,
  "status": "ok",
  "warnings": [],
  "artifacts": ["search-index.json"]
}
```

- **前置输入与产物。** 每个插件读取独立复制的公开站点暂存文件，写入自己的输出目录。构建缓存采用过硬链接，插件输入应与缓存和正式暂存目录使用不同的文件对象。宿主验证产物列表、文件大小、相对路径、Windows 重解析点和路径冲突，通过后将文件放入 `assets/plugins/<plugin-id>/`。必需插件全部通过后才上传。 [构建缓存](../internal/buildcache/cache.go)
- **后置输入。** `payload` 包含本次成功发布的目标列表，已知时提供公开地址、CID 和托管核验时间。提供的字段按钩子定义，由宿主挑选。程序可以使用自己配置的服务凭据执行后置动作。
- **错误与日志。** 业务失败使用 `status: "error"`，并返回 `error.code` 和 `error.message`。宿主为启动失败、非零退出、进程超时和无效响应记录可区分的错误。前置失败按站点策略处理。发布任务详情显示插件名称、执行阶段、耗时、结果及截断后的诊断信息。

### 执行权限

首版运行站长明确安装并启用的本地插件。进程具备当前 Windows 用户的访问权限，因此安装界面应清楚展示来源和版本。宿主按白名单构造运行环境和请求，只向插件交付当前接入点约定的字段、工作目录和配置。站点资料库、备份、内建发布目标的令牌和 IPNS 私钥由宿主持有。用 Windows Job Object 管理关联子进程，超时或取消时清理进程树。面向未知来源的插件开放运行时，需要独立设计并验收操作系统级隔离。 [Windows Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects)

## 发布中如何接入

### 订阅只读进度

1. 在 `plugin.json` 声明 `"subscriptions": ["publish.progress"]`，并在站点插件设置中启用该订阅。宿主为每个发布任务的每个已启用订阅启动一个进程，通过标准输入持续发送事件，每行一个 UTF-8 JSON 对象。首条事件给出当前状态，之后发送阶段变化和目标进度。
2. 宿主把现有阶段回调、队列核验状态和各目标上报的数据统一为事件。`status` 沿用任务状态。`stage` 使用 `preparing`、`pre-publish`、`publishing-ipns`、`syncing-services`、`deploying`、`verifying` 或 `finished`，按本次发布实际执行的阶段发送。涉及某个目标时附带 `targetId`。定量进度包含 `completed` 和 `unit`，例如 `bytes` 或 `files`。总量已知时附带 `total`，其余情况显示已完成量或阶段提示。 [现有阶段回调](../internal/publisher/stage.go) · [发布队列](../library_publish_queue.go)
3. `sequence` 在同一个 `streamId` 内递增。重连或应用重启后，宿主用新的 `streamId` 发送当前状态，`taskId` 保持不变。实时进度采用尽力投递，宿主用有界队列合并频繁更新，优先投递阶段变化和已保存的最终状态，再关闭事件流。慢订阅或进程退出由宿主单独处理，发布队列照常执行。可靠的成功通知使用 `post-publish`。

下面是自定义目标上传期间的一个事件。示例排版为多行，实际通过标准输入发送时编码为一行。

```json
{
  "protocolVersion": 1,
  "type": "event",
  "event": "publish.progress",
  "taskId": "task-001",
  "siteId": "site-001",
  "streamId": "stream-001",
  "sequence": 7,
  "payload": {
    "status": "publishing",
    "stage": "deploying",
    "targetId": "self-host-primary",
    "progress": { "completed": 1048576, "total": 2097152, "unit": "bytes" }
  }
}
```

事件只提供任务标识、进度和经筛选的可公开结果。订阅进程只消费标准输入，诊断写标准错误。宿主根据主任务和目标回执更新状态。

### 接入自定义发布目标

1. **声明目标类型。** 插件在 `publishTargets` 中声明类型、名称和配置字段。用户安装插件后，在「站点设置 → 发布目标」添加配置实例。类型由插件定义，实例的 `targetId` 由宿主生成。同一类型可添加多个实例，分别配置终点和凭据。
2. **上传已固定的站点快照。** Kinpage 向目标插件提供站点快照的独立副本、本次任务和目标实例标识，以及该目标专用的配置。多个目标使用同一个 `snapshotId` 所标识的站点版本。宿主保存该标识及可用于重试的快照，至少保留到任务的目标重试期结束。常规发布阶段由 Kinpage 控制，目标插件负责自己的传输、远端提交和目标侧核验。 [内建目标调度](../deployment.go)
3. **报告进度和最终结果。** 目标插件执行时在标准输出逐行返回 `progress` 消息，宿主把它转换成该目标的只读进度事件。完成后返回一条 `result`。远端已接受并完成本次发布后才返回 `ok`，可同时提供公开 HTTPS 地址或远端版本号。确定失败返回 `error` 及错误原因。宿主把每个目标的结果写入发布任务，并沿用至少一个目标成功且适用核验完成的规则。任务详情保留部分失败的目标，单独重试时复用原快照。同一目标已经接收更新版本时，旧任务的重试标记为已被取代。`post-publish` 在任务首次进入成功状态时登记一次。 [发布结果](../internal/publisher/publisher.go) · [结果汇总](../library_publish_queue.go)
4. **取消和恢复。** 宿主取消时向目标进程的标准输入发送 `{"type":"cancel"}`，给程序短暂时间停止传输并判断远端状态，必要时结束进程。已确认未提交可返回 `cancelled`，已确认提交则保留成功回执。若远端结果不明，返回或由宿主标记 `unknown`。目标声明 `idempotent: true` 时，宿主可用同一个 `invocationId` 和相同的版本及配置安全重试，目标负责查询或返回原操作的结果。其他结果不明的目标进入待确认。新的发布任务生成新的调用标识。

下面的示例声明一个自建静态托管目标。宿主根据 `fields` 生成站点配置表单，普通值通过 `settings` 传入，凭据通过 `secrets` 仅传给对应目标进程。发布记录和进度事件只保留经过筛选的字段。

```json
{
  "id": "com.example.static-host",
  "version": "1.0.0",
  "protocolVersion": 1,
  "entrypoint": "static-host.exe",
  "publishTargets": [
    {
      "type": "com.example.static-host",
      "name": "自定义静态托管",
      "idempotent": true,
      "fields": [
        { "key": "endpoint", "label": "服务地址", "type": "url", "required": true },
        { "key": "token", "label": "访问令牌", "type": "secret", "required": true }
      ]
    }
  ]
}
```

目标进程收到的第一条标准输入消息是发布请求。宿主保留输入流用于发送取消消息，进程可以边上传边处理该消息。示例的地址、路径和令牌均为占位值。

```json
{
  "protocolVersion": 1,
  "type": "publish-target",
  "taskId": "task-001",
  "siteId": "site-001",
  "targetId": "self-host-primary",
  "targetType": "com.example.static-host",
  "invocationId": "task-001:publish-target:self-host-primary",
  "payload": {
    "snapshotId": "snapshot-001",
    "inputDir": "C:/PluginWork/task-001/target-input",
    "settings": { "endpoint": "https://upload.example.net/" },
    "secrets": { "token": "EXAMPLE_TOKEN" }
  }
}
```

目标进程返回的标准输出示例。`completed`、`total` 和 `unit` 会映射到 `publish.progress`。宿主收到有效的最终 `result` 后校验进程退出状态，并据此记录目标的结果。

```jsonl
{"type":"progress","completed":1048576,"total":2097152,"unit":"bytes"}
{"type":"result","status":"ok","publicUrl":"https://blog.example.net/","remoteVersion":"release-001"}
```

## 中断、重试和重复执行

1. **前置可重跑。** 前置插件面向本次暂存输入做检查或生成文件。取消、失败或重新准备任务时，宿主丢弃对应临时产物，重新准备后在新的工作目录运行。外部通知等有副作用的动作放在发布完成之后。
2. **后置可恢复。** 在同一次资料库写入中保存发布成功与待执行的后置任务，后台任务按标识原子领取待执行记录。以发布任务 ID、钩子和插件 ID 标识一次动作，重试沿用原 `invocationId` 和输入。只有新发布任务产生新调用。 [发布任务持久化](../internal/store/publish_tasks.go)
3. **外部已执行但回执丢失。** 插件用 `invocationId` 对外部副作用去重，例如传为目标服务的幂等键。能处理重复请求的后置插件可在清单的可选字段 `idempotentHooks` 声明 `post-publish`，站点可为它启用有次数上限的退避重试。其余在结果不明时标记「待确认」，由用户核对外部状态后处理。任务状态页能查看和重试单个插件动作。

## 实施与验收

1. 先实现清单解析、站点启用、进程调用和日志，用单个外部插件跑通 `pre-publish`。发布前校验失败要能阻断，生成的资源要能进入实际发布的暂存目录。
2. 接入队列成功状态，用测试插件跑通 `post-publish` 和重启恢复。插件可单独重试，成功的发布结果继续可用。
3. 将现有阶段回调和托管核验状态接入 `publish.progress`，用测试订阅者验证正常读取、慢订阅和重启恢复。
4. 接入自定义发布目标，用单个测试目标验证上传、进度和回执，再覆盖自定义目标与内建目标混合发布、超时和重试。
5. 用 Windows 本机发布、手机发起发布及本地 API 发起发布验证同一份插件与目标配置。外部脚本和 HTTPS Webhook 可作为后续接入方式，沿用相同的事件定义。

| 场景 | 验收条件 |
| --- | --- |
| 安装与站点设置 | 支持识别清单和协议版本。两个站点能使用不同的启用状态、顺序和前置失败策略。已有站点可直接继续发布。 |
| 前置失败与产物 | 原生、导入站点均能执行前置插件。必需插件失败时线上保留上一版，告警模式下发布可继续。越出产物范围的文件被拒绝，构建缓存可继续使用。 |
| 发布进度 | 进度订阅能收到当前状态、阶段变化和目标进度。重连后用同一个任务 ID 接收最新状态。慢订阅和订阅进程退出时发布任务正常结束。 |
| 自定义目标 | 仅配置自定义目标也能发布。同一快照可发往内建和自定义目标。每个目标的进度和结果可查看，部分失败能单独重试。 |
| 目标取消与回执 | 取消时可结束关联进程。用投递成功但回执丢失的测试目标验证幂等重试和待确认状态。 |
| 后置时机 | 普通成功发布在结果保存后产生后置动作。配置托管核验的发布等当前 CID 核验通过才产生动作。重新打开 Windows 后能继续执行已登记的动作。 |
| 失败与重复 | 程序挂起时宿主能结束其进程树。重启或回执超时后复用原调用 ID。幂等示例插件只产生一次外部效果，结果不明的其他插件等待核对。 |

实现后从 `windows/` 运行 `bun run check`，并使用 Windows 实机验证外部程序、发布队列重启恢复和取消。引入或变更依赖时运行 `bun run security:check`。 [仓库检查指引](../../docs/git-workflow.md)
