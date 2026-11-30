# [分享创造] 邻页（Kinpage）v0.1.1 发布：Windows 原生本地优先博客写作、IPFS 发布与 RSS/ENS 阅读器（Go + MyGo）

花了不少时间，把自己在 Windows 上实现的 [Planetable/Planet](https://github.com/Planetable/Planet) 移植版做到了第一个正式版本 **v0.1.1**，正式改名为 **邻页（Kinpage）**，MIT 开源，来 V 站分享一下，求拍砖和建议。

**先坦白说明**：这个项目的代码**不是我一行行手写的，而是全程借助 AI Agent 工具写出来的**——我负责提需求、定界面与交互细节、做实测和验收，Agent 工具负责写代码、补测试和修问题。

- **GitHub**：https://github.com/puremixlab/kinpage
- **Releases**：https://github.com/puremixlab/kinpage/releases
- **平台**：Windows 10 / 11 x64（独立安装包 + MSIX 打包支持）

---

## 技术栈（无 Electron）

- **桌面 UI**：`Go` + [MyGo](https://github.com/egoist/mygo) (`v0.10.0`) + [lobe-mygo](https://github.com/lobehub/lobe-mygo) 纯原生界面（之前把旧 WebView 前端整体移除了，目前 WebView2 仅作为沙箱用于模板预览和订阅原文网页查看）
- **去中心化与存储**：内置 `IPFS Kubo`（loopback HTTP RPC 直连，低功耗 desktop 配置），本地数据文件存储，兼容 `.planet` 备份格式与原版 Local API
- **辅助工具链**：Bun + PowerShell（构建、文档/代码检查与安全扫描）

---

## v0.1.1 主要功能

1. **原生三栏界面 + 写作台（Writing Desk）**
   - 置顶写作台：日期刊头 + 日 / 周 / 月纯方格写作热力图 + 4 枚可拖拽本地写作勋章 + 5 阶 3D 奖杯荣誉墙（纯本机计算，不联网）+ 草稿纸面 + 3:2 文章卡片。
   - 支持系统托盘常驻后台（关闭窗口继续保持 Kubo / IPNS / Local API 运行），支持简中 / 繁中 / English 实时切换。

2. **Markdown 写作与站点管理**
   - 分栏实时预览、粘贴/拖入图片音视频附件、封面图管理、自定义发布日期、跨站点移动、`.article.zip` 单篇导入导出、站点归档。
   - 一些个人偏好的小彩蛋：编辑器里加了「苹果树」本地写作灵感提示、可选轻量桌宠「阿墨（Amo）」、4 款可切换桌面图标、12 款原创站点头像。

3. **13 套内置站点模板**
   - 兼容原版模板外，新增 8 套原创模板（杂志、作品集、公开笔记、Newsletter、更新日志、播客含 `podcast.xml`、旅行手记、链接收藏），支持沙箱预览与静态 HTML 导出。

4. **多通道发布 & Local API**
   - 内置 Kubo 一键发布到 IPFS / IPNS、后台自动续期、`Ctrl+O` 打开 CID / IPNS / `.eth` / `.sol` / `.bit` / `.fc`。
   - 支持 **Cloudflare Pages**、**SSH (rsync)**、**Pinnable**、**Filebase**、**dWebServices.xyz**。
   - 内置 Local API（`127.0.0.1`，含 `/app/` Web Client）与 `pn` CLI 工具。

5. **订阅阅读与本地检索**
   - 支持 RSS / Atom / JSON Feed、首页自动发现、IPNS 与 `.eth` 站点。
   - 今天 / 未读 / 收藏智能视图、6 类星标、交互式 GFM 待办、离线固定阅读、BM25 + 语义混合检索、语音朗读，以及可选本地 AI 助手（Ollama / LM Studio / OpenAI 兼容）。

6. **重构后的设置窗口**
   - 全局设置与站点设置均支持**字段级搜索**、目标项高亮和「返回搜索结果」，应用日志支持页内关键词过滤。

---

## 坦诚说几个当前已知情况

- 目前还是未签名安装包（附 SHA-256），首次运行可能会触发 Windows SmartScreen。
- 已知有几个体验小坑已经记到仓库的 `docs/buglist.md`（比如 `eth.limo` / `eth.sucks` 这类慢速网关限速时，头像 6s 和正文大图 20s 超时容易掐断，以及本地文章相对路径附件在原生阅读页的加载），准备下一版集中修掉。

欢迎有兴趣的 V 友下载试用，有任何 Bug、设计槽点或者功能建议都欢迎直接回帖或提 Issue，感谢！
