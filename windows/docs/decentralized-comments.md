# Kinpage Windows 去中心化评论方案

**状态**　设计提案。本文给出 Windows 和服务端的实施范围，联调验收待执行。

首版面向通过 IPNS 或 ENS 发布的 Kinpage 站点。读者在文章页用 Nostr 身份留言或回复，Windows 离线期间由在线中继收件。站长在 Windows 同步、审核和导出评论，批准公开归档的评论随站点发布。站长可以配置自己的中继，并保留可在其他节点验证的原始签名事件。 [原始讨论](https://share.google/aimode/b3r6lSXhfICtA8jat)

```mermaid
flowchart LR
    Reader["读者浏览器"] -->|"签名、投递和订阅"| Relay["Nostr 评论中继 A / B"]
    Relay -->|"同步原始签名事件"| Windows["Kinpage Windows"]
    Windows -->|"审核后生成站点快照"| Pin["IPFS / KinPin"]
    Pin -->|"文章与历史评论"| Reader
```

KinPin 按站点的 IPNS 或 ENS 来源固定和核验网站快照。`ethna-gateway` 提供公开访问入口。`kin-remote` 的 `/remote/v1` 负责将已配对手机的请求转给在线桌面。新增的评论中继负责持久化评论事件和实时订阅。 [KinPin](https://github.com/puremixlab/kinpin) · [ethna-gateway](https://github.com/puremixlab/ethna-gateway) · [Windows 手机协同发布](mobile-publish-tasks.md#运行中继)

## 评论如何关联到文章

启用评论时，以**站点 IPNS 名称和文章 UUID**组成一个固定的规范 HTTPS 地址，并把规范地址保存到资料库和已发布页面。地址的路径大小写和尾斜杠由生成器统一，去掉查询参数和片段。文章改标题、改 slug、换访问网关或发布新 CID 后，页面仍写入同一个地址。恢复原站点时从备份恢复这份关联。现有渲染器已经按文章 ID 生成文章目录，可在这一层写入评论标识。 [文章渲染](../internal/sitegen/template.go) · [NIP-73](https://github.com/nostr-protocol/nips/blob/master/73.md)

评论统一使用 NIP-22 的 `kind:1111`，内容使用纯文本。大写标签指向根文章，小写标签指向直接回复的对象。 [NIP-22](https://github.com/nostr-protocol/nips/blob/master/22.md)

| 事件 | 根标签 | 父标签 |
| --- | --- | --- |
| 直接评论文章 | `I` 为文章规范地址，`K` 为 `web` | `i` 为同一个规范地址，`k` 为 `web` |
| 回复某条评论 | 保留原来的 `I` 和 `K` | `e` 指向父评论事件 ID，`k` 为 `1111`，`p` 为父评论作者公钥 |

网页和 Windows 使用相同的 `kinds` 与大写 `#I` 过滤器。下例的网关名称和 `SITE_IPNS` 均为占位值。中继通过 `EOSE` 标记本轮历史事件返回结束，后续仍可推送符合条件的新事件。 [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)

```json
[
  "REQ",
  "article-comments",
  {
    "kinds": [1111],
    "#I": ["https://gateway.example.net/ipns/SITE_IPNS/30ee7516-4a16-4e7c-bb21-8bdf9c8cff01/"]
  }
]
```

## Windows 和文章网页

### 设置与公开网页

- 在站点设置增加评论开关和可编辑的中继地址。已有站点由站长主动开启。试点先接一套内置模板，把 TypeScript 编译出的评论脚本和样式作为站点资源发布。
- 网页直接展示站点快照里已归档的历史评论，同时订阅中继。合并前校验事件 ID、签名、根文章和父评论关系，以事件 ID 去重。只按纯文本渲染留言。中继全部离线时，文章和归档评论仍可由能访问该快照的读者读取。
- 读者用 NIP-07 签名器授权发帖或回复，私钥由签名器保管。前端将同一个签名事件投递到配置的节点，收到 `OK` 后更新对应节点的送达状态。回执超时后重试原事件，保留相同事件 ID。 [NIP-07](https://github.com/nostr-protocol/nips/blob/master/07.md) · [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)

`ethna-gateway` 的 `/ipns/` 路径入口对页面启用沙箱，文档处于不透明源。联调时分别验证脚本和归档资源加载、WebSocket 连接以及签名器能否注入。Windows 生成的静态评论区可以直接阅读。签名不可用的入口提供普通 HTTPS 文章链接，沿用原文章的评论标识。 [网关路径代理](https://github.com/puremixlab/ethna-gateway/blob/main/ipns-route.mjs)

### 同步、审核和备份

- 新增站长收件箱，支持按篇同步、批准归档、隐藏、恢复和导出。保存原始签名事件、每个节点的同步进度及审核状态。重连时回补一段已查询的历史并按事件 ID 合并，避免只靠最新时间戳而漏掉晚到的事件。
- 默认实时显示签名有效且通过站点显示规则的评论。只有站长批准的评论进入公开归档。隐藏规则随新版站点发布，并同时应用于归档和实时事件。审核备注等本地数据随资料库备份保存。恢复原站点后应保留评论关联和审核状态。
- 评论者撤回留言时，按 `kind:5` 和 `#e` 查询已知评论对应的撤回事件，核对撤回事件与原评论由同一公钥签名，再更新本地和线上显示。保留撤回记录，避免节点回补时重新显示。已分发的旧 CID 和第三方副本可能仍可访问。 [NIP-09](https://github.com/nostr-protocol/nips/blob/master/09.md)

### 将归档接入发布

Windows 在发布暂存目录中生成每篇文章的 `comments.json`，并把批准公开的内容预渲染到文章 HTML。数据文件保留事件原始签名，供后续校验和迁移。普通站点与导入站点各有暂存入口，两条路径都应写入同一份已保存的评论和显示规则。同步在后台运行，发布使用本地可用的归档。中继故障时显示同步状态，文章发布仍可继续。 [Windows 发布入口](../library_publish.go) · [站点暂存](../internal/publisher/publisher.go) · [导入站点暂存](../internal/migration/public.go)

站长更新归档或隐藏规则后，可以通过现有发布入口生成新站点 CID。已配置 KinPin 的站点沿用现有同步流程，联调时核对托管快照的目标 CID 和该快照内的评论文件。 [KinPin 同步代码](../internal/services/kinpin.go)

## 服务端节点

### 部署一台试点中继

1. **准备入口。** 用 Linux、Docker Compose 和 Nginx 部署独立的 Nostr 服务，首版候选为 strfry。拟议官方入口为 `wss://comments.ethna.me/`。配置 DNS、TLS 和 WebSocket Upgrade，验证长连接和重连。若沿用 `ethna.me`，核对现有 Cloudflare 通配 Worker 路由，确保评论流量命中中继。 [strfry](https://github.com/hoytech/strfry) · [网关部署说明](https://github.com/puremixlab/ethna-gateway#部署)
2. **持久化与接入策略。** 锁定已验收的中继版本，把 LMDB 放入独立持久卷。试点手动登记可接受评论的站点与文章标识，开放读取。写入策略核对签名、事件类型、文章作用域和正文大小，限制每 IP、公钥和连接的频率与查询资源。写入节点同步登记规则；站点登记校验与读者的签名分开处理。 [strfry 插件接口](https://github.com/hoytech/strfry/blob/master/docs/plugins.md)
3. **对外能力验证。** 验证 NIP-11 信息入口，以及 NIP-01 的 `EVENT`、`OK`、`REQ`、`EOSE` 和 `CLOSE`。用测试站点写入一条 `kind:1111` 评论，按大写 `#I` 查询。重启容器后，再查同一事件 ID。验证与本站评论匹配且由原作者签名的 `kind:5` 撤回事件能入库并参与节点同步。 [NIP-11](https://github.com/nostr-protocol/nips/blob/master/11.md) · [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)
4. **备份与监控。** 定期导出 JSONL 到另一位置，同时备份节点配置和接入登记。配置磁盘用量、连接数、写入拒绝、读写探测及备份失败告警。用独立测试实例演练导入，校验原事件 ID 和签名仍有效，并检查撤回记录。部署交付包括 Compose、反代配置、写入策略、探测及恢复步骤。 [strfry 导入导出](https://github.com/hoytech/strfry#exporting-data)

### 增加独立节点

正式上线时配置两个可独立运行的中继。主、备节点用独立主机和存储，承担读取和写入。浏览器并行投递同一个签名事件。一个节点回执成功时显示已送达，并记录副本尚未确认的状态。客户端读取两边并按事件 ID 合并。配置节点间补同步或补投递机制，覆盖仅一个节点收到事件的情况，补同步范围包含相关撤回记录。 [strfry 跨节点同步](https://github.com/hoytech/strfry#sync)

迁移节点时，先导入原签名事件和撤回记录，再核对按文章查询的结果，最后更新站点的中继列表并重新发布。节点保留期由运营策略明确，站长可通过 Windows 归档和导出保留自己的副本。发布回退时可以继续提供上一个已核验的网站快照。 [KinPin](https://github.com/puremixlab/kinpin)

## 实施顺序与验收

1. **试点网页和节点。** 用一篇文章、一套模板和一个测试中继跑通签名、投递、回执、历史查询和楼中楼。
2. **接入 Windows。** 打通站点开关、收件箱、归档、备份和发布，核对 KinPin 托管快照确实包含新评论。
3. **部署独立节点。** 完成双节点读写、断线回补和异机恢复后扩大模板覆盖。普通访客免扩展发帖和 Windows 内直接回复需要单独验证签名及身份恢复。

| 验收场景 | 通过条件 |
| --- | --- |
| 跨网关与更新 | 两篇文章的评论互不串楼。同一篇文章走 UUID、slug、ENS、IPNS 和 KinPin 入口，换 CID 后仍命中同一个 `#I`。 |
| 签名和重试 | 顶层留言和楼中楼关联正确。签名校验失败的事件不显示。同一事件重复投递仅出现一次，页面能显示各节点回执结果。 |
| 站长离线 | Windows 关闭时读者可留言。Windows 重新打开后能同步该留言并归档。 |
| 主节点故障 | 备用节点能读历史并接收新留言。主节点恢复后补齐事件，重连后列表保持去重。 |
| 全部中继离线 | 公开快照仍可访问时，文章页显示已归档评论。Windows 可带上本地已有归档继续发布文章。 |
| 审核与撤回 | 新版快照和实时列表一致执行隐藏规则。有效撤回能从两路显示中移除原评论，节点恢复或迁移后不会把它带回来。 |
| 归档与恢复 | 原生站点和导入站点均可生成评论归档，KinPin 的快照 CID 与发布结果一致。恢复站点备份或导入中继备份后，原签名事件可验证，文章关联保持一致。 |
| 网关沙箱 | 路径入口可读取静态评论。能签名的公开入口成功完成投递，签名不可用的入口能跳到对应文章的 HTTPS 签名入口。 |

实现合并前从 `windows/` 执行 `bun run check`。引入或变更依赖时同时执行 `bun run security:check`。公网中继、真实网关和节点恢复场景按上表单独记录实测结果。 [仓库检查指引](../../docs/git-workflow.md)
