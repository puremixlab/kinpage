<div align="center">

<a href="docs/branding/README.md">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/branding/kinpage-horizontal-reversed.svg">
    <img src="docs/branding/kinpage-horizontal-color.svg" alt="邻页 · Kinpage" width="320">
  </picture>
</a>

<h3>面向 Windows 的去中心化博客写作、IPFS 发布与订阅阅读桌面应用。</h3>

<p>
  <a href="https://github.com/puremixlab/kinpage/releases"><img src="https://img.shields.io/github/v/release/puremixlab/kinpage?include_prereleases&label=release&color=007aff" alt="最新版本"></a>
  <a href="https://github.com/puremixlab/kinpage/actions/workflows/windows-ci.yml"><img src="https://github.com/puremixlab/kinpage/actions/workflows/windows-ci.yml/badge.svg" alt="Windows Checks"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20x64-0078d4" alt="平台：Windows x64">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-2ea043" alt="MIT 许可证"></a>
  <a href="https://awesomemygo.dev/apps/planet-windows"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo"></a>
</p>

<p>
  <a href="https://apps.microsoft.com/detail/9NJ4SKP15ZSD?hl=zh-cn&gl=CN&mode=direct">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://get.microsoft.com/images/zh-cn%20light.svg">
      <img src="https://get.microsoft.com/images/zh-cn%20dark.svg" alt="从 Microsoft 获取" width="200">
    </picture>
  </a>
</p>

<p>
  <a href="README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="#下载安装">下载安装</a> ·
  <a href="#核心特性">核心特性</a> ·
  <a href="#发布与在线访问生态">发布与在线访问生态</a> ·
  <a href="#界面预览">界面预览</a> ·
  <a href="#从源码运行">从源码运行</a> ·
  <a href="windows/README.md">完整使用指南</a>
</p>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/workspace-dashboard-dark.png">
  <img src="docs/screenshots/workspace-dashboard.png" alt="邻页（Kinpage）原生写作台，展示日期刊头、可拖拽 3D 写作徽章、日/周/月写作热力条、草稿大纸面与 3:2 活版印纸文章卡片" width="900">
</picture>

<p><sub><strong>邻页 · Kinpage</strong> — 基于 macOS 原版 <a href="https://github.com/Planetable/Planet">Planetable/Planet</a> 独立开发的 Windows 原生桌面应用，采用 MyGo 原生界面构建。</sub></p>

</div>

---

## 核心特性

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>原生 macOS 风格写作台与内容管理</strong><br />
      三栏 MyGo 原生界面，侧栏置顶 Sequoia 活版印纸风格<strong>写作台</strong>（带轻微视差的日期刊头、日/周/月 14 周热力条、可拖拽 3D 写作徽章、写作荣誉墙、本地年度写作回顾与悬停暗房显影的 3:2 文章卡片）；内置编辑器苹果树写作灵感、可选 Amo 桌面小宠与 4 款应用图标。支持 Markdown 分栏编辑、原生 <code>flowchart</code> / <code>mermaid</code> 流程图渲染（静态站点导出内联 SVG）、草稿自定义 URL slug、批量及拖拽附件上传、文章按时间倒序排列并支持发布草稿后自动后台发布站点、阅读器与静态文章页浮动目录大纲面板（标题树、滚动高亮、点击跳转、阅读进度条与预计阅读时间）、快捷发文、跨站点移动文章、<code>.article.zip</code> 单篇导入导出与 <code>podcast.xml</code> 播客生成。
    </td>
    <td width="50%" valign="top">
      <strong>内置 IPFS / IPNS、ENS 与本地 API</strong><br />
      随包内置 Kubo 节点，支持自动发布、后台 IPNS 续期、快速/完整重建、<code>Ctrl+O</code> 打开 IPFS 资源（CID / IPNS / <code>.eth</code> / <code>.sol</code> / <code>.bit</code> / <code>.fc</code>）、站点级 ENS（<code>.eth</code>）绑定与一键复制 <code>ipns://</code> Content Hash、实时流量与中继诊断、可切换公共 IPFS 网关（<code>ethna.me</code>、<code>eth.sucks</code>、<code>Aleph Cloud</code>、<code>dweb.link</code>、<code>ipfs.io</code>）、一键复制已发布地址与文章本地/公网浏览器预览，以及对齐原版的 Local API（<code>/v0/id</code>、<code>/public/*</code> 静态预览与内置 <code>/app/</code> Web 客户端）。
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>订阅、ENS 与离线阅读</strong><br />
      支持 RSS、Atom、JSON Feed、网站首页自动发现、IPNS 与 ENSIP-15 <code>.eth</code> 站点；提供「今天 / 未读 / 收藏」智能视图与 6 类多类型星标、可交互待办清单、原生流程图渲染、隐私增强 YouTube 嵌入、沙箱原网页切换、BM25 + 语义混合检索、语音朗读及离线固定阅读。
    </td>
    <td width="50%" valign="top">
      <strong>站点模板、备份、Web3 与外部集成</strong><br />
      内置 13 套模板，包含 Planet 原版及邻页原创版式，支持沙箱内嵌预览和静态 HTML 导出。支持 <code>.planet</code> 备份导入导出与数据仓库迁移，集成 <strong>Kinpin</strong>（<code>pin.ethna.me</code>）核验托管固定服务、Cloudflare Pages、SSH/rsync、Pinnable、Filebase、Farcaster <code>.well-known/farcaster.json</code>、EIP-681 ETH 打赏、Plausible、Telegram 与 X 同步。
    </td>
  </tr>
</table>

## 发布与在线访问生态

桌面端去中心化博客最常见的痛点在于“关掉电脑后，读者就打不开站点”。邻页现已将发布后的访问、解析与在线持久托管三个环节完整打通，形成一条面向普通浏览器的端到端发布链路：

1. **公共网关与访问入口 — [`ethna.me`](https://ethna.me/)**
   访客无需安装任何插件，用普通浏览器即可直接浏览 ENS 或 IPNS 站点。首页支持中英文切换与地址直达，并以 Puremix 为示例直观展示 `puremix.eth` 的访问方式，同时完善了品牌图标、分享卡片、搜索元数据与地区访问提示。站点提供两种入口形态：
   - **子域名入口**（适合日常传播与分享）：例如 [`puremix.ethna.me`](https://puremix.ethna.me/)
   - **`/ipns/` 路径入口**（地址栏保留原路径，也兼容原生 IPNS 名称）：例如 [`ethna.me/ipns/puremix.eth/`](https://ethna.me/ipns/puremix.eth/)

   网关运行在 Cloudflare Workers 上，并已与 GitHub 联动——代码合入 `main` 且自动测试通过后即刻发布上线。

2. **自建 DNSLink 解析服务 — [`dns.ethna.me`](https://dns.ethna.me/dns-query?name=_dnslink.puremix.eth&type=TXT)**
   当网关需要解析 `puremix.eth` 等 ENS 域名时，独立部署的解析器会直接从以太坊读取该域名的 ENS Content Hash，并将其转译为 Kubo 可识别的 DNSLink `TXT` 记录，从而顺着 IPNS 名称或内容地址定位到最新站点版本。解析服务部署在自有服务器上，并通过 Redis 缓存加速重复查询。

3. **Kinpin 核验固定与托管服务 — [`pin.ethna.me`](https://pin.ethna.me/activate)**
   站主通过钱包登录，使用开通码登记 ENS 或 IPNS 名称即可领取专属站点令牌（[开通页](https://pin.ethna.me/activate) · [站点设置](https://pin.ethna.me/settings)）。此后 Kinpin 会自动跟踪站点更新，将文章页面、图片与样式表等全站资源一并抓取固定到在线服务器。新版本只有在完整下载并通过核验后才会原子切换线上地址；同步期间读者仍可正常浏览上一个已核验版本，且每个历史版本都保留独立快照链接。邻页客户端已内置 Kinpin API 对接，发布后可自动触发同步并实时查看核验状态。

**完整离线访问闭环**：在邻页里照常写文章并点击发布，待 Kinpin 完成本次发布的抓取核验后即可关闭电脑。只要在 Kinpin 站点设置中开启了「通过公共网关提供已核验版本」，且 `puremix.eth` 仍指向同一发布源，读者访问 `puremix.ethna.me` 时仍能流畅打开文章与图片，由在线服务器持续提供内容。

## 界面预览

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/subscription-reader-dark.png">
        <img src="docs/screenshots/subscription-reader.png" alt="邻页（Kinpage）三栏阅读界面，展示订阅列表、文章列表与图文正文" width="100%">
      </picture>
      <br />
      <sub><strong>三栏订阅阅读</strong> — 订阅导航、文章列表与原生图文阅读视图。</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-editor-dark.png">
        <img src="docs/screenshots/writing-editor.png" alt="Markdown 编辑器与本地私有草稿控制" width="100%">
      </picture>
      <br />
      <sub><strong>Markdown 编辑器</strong> — 专注写作，清晰区分本地私有草稿与公开发布。</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-metadata-dark.png">
        <img src="docs/screenshots/writing-metadata.png" alt="Markdown 分栏实时预览与标签附件管理" width="100%">
      </picture>
      <br />
      <sub><strong>标签、附件与分栏预览</strong> — 在编辑区原地管理文章元数据并实时分栏预览。</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/settings-dark.png">
        <img src="docs/screenshots/settings.png" alt="邻页（Kinpage）分层全局设置窗口，展示多语言与公共 IPFS 网关切换" width="100%">
      </picture>
      <br />
      <sub><strong>分层设置与多语言</strong> — 即时切换简体中文、繁體中文、English、公共 IPFS 网关、应用图标与桌面小宠。</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-achievements-dark.png">
        <img src="docs/screenshots/writing-achievements.png" alt="邻页（Kinpage）写作荣誉墙，展示无框 3D 写作徽章、奖杯等级、累计进度与成就编号" width="100%">
      </picture>
      <br />
      <sub><strong>写作荣誉墙</strong> — 本地统计生成的无框 3D 写作徽章展示，附奖杯等级、里程碑进度与成就编号。</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/year-review-dark.png">
        <img src="docs/screenshots/year-review.png" alt="邻页（Kinpage）本地四章节年度写作回顾" width="100%">
      </picture>
      <br />
      <sub><strong>年度写作回顾</strong> — 纯本地生成的四章节写作节律叙事回顾，不上传任何数据。</sub>
    </td>
  </tr>
</table>

## 下载安装

| 版本 | 适用平台 | 运行环境 | 校验与说明 |
| --- | --- | --- | --- |
| **[邻页 · Kinpage v0.1.8](https://github.com/puremixlab/kinpage/releases/tag/v0.1.8)** | Windows x64 | Windows 10/11 + WebView2 Runtime | [Release 页面](https://github.com/puremixlab/kinpage/releases)（支持 Microsoft Store MSIX / 独立 NSIS 安装包、SHA-256 与源码归档） |

可从 Release 页面下载 Windows x64 安装包。商店构建和侧载要求见 [MSIX 打包文档](windows/docs/msix-packaging.md)。

> [!NOTE]
> **已发布的 v0.1.8 NSIS 和 MSIX 安装包均未签名。** 可用发行页公布的 SHA-256 校验下载文件的完整性。签名稳定版仍需核验发布者并完成 Windows 原生验收。详见[稳定版发行规范](docs/releasing.md)。

> [!WARNING]
> 导出的 `.planet` 备份包含**未加密的 IPNS 私钥**，请妥善保管，切勿上传到公开仓库或网盘。

## 快速上手

- **订阅站点**：点击侧栏左下角的 **设置** 并选择 **关注订阅…**，输入网站首页（例如 `https://olivida.eth.limo`）、RSS / Atom / JSON Feed 地址、IPNS 地址或 `.eth` 域名，点击 **关注** 即可开始阅读。
- **创建并发布站点**：点击右上角 **写文章**（或 **设置 → 新建站点…**）新建站点并撰写 Markdown 草稿。草稿默认仅保存在本机，点击工具栏 **发布** 会将整个站点及已保存附件公开发布到 IPFS / IPNS。
- **常用快捷键**：`Ctrl+N` 新建文章、`Ctrl+D` 快捷发文、`Ctrl+E` 编辑当前文章、`Ctrl+F` 切换列表搜索、`Ctrl+O` 打开 IPFS / IPNS / ENS 资源、`Ctrl+,` 打开设置。

详细功能说明、离线固定与各项第三方服务配置请参阅[完整使用指南](windows/README.md)。

## 从源码运行

**环境准备**：Windows x64、Git、[Go 1.27.4](https://go.dev/dl/)（或兼容工具链）、[Bun](https://bun.sh/)、WebView2 Runtime；如需打包安装程序还需安装 [7-Zip](https://www.7-zip.org/)。

```powershell
git clone https://github.com/puremixlab/kinpage.git
cd kinpage/windows
bun install --frozen-lockfile
powershell -NoProfile -File scripts/prepare-kubo.ps1
bun run dev
```

### 常用开发命令

以下命令均在 `windows/` 目录执行：

| 命令 | 说明 |
| --- | --- |
| `bun run dev` | 启动 Native UI 桌面应用开发环境 |
| `bun run check` | 运行完整质量检查：文档、Go 格式、`go vet`、工具与发布脚本测试、Go 测试 |
| `bun run check:docs` | 仅修改[文档白名单](docs/git-workflow.md#纯文档检查)时的轻量检查（仅需 Git 和 Bun） |
| `bun run security:check` | 运行依赖漏洞安全扫描（需联网） |
| `bun run build:exe` | 快速仅打包 `Kinpage.exe` 及运行资源到 `windows/build/exe/windows-amd64/`（跳过安装包制作） |
| `bun run build` | 构建程序与独立安装包，输出到 `windows/build/windows-amd64/`（构建前先关闭 Kinpage/Kubo） |

## 技术栈

- **桌面界面与壳层**：[MyGo](https://github.com/egoist/mygo)（`v0.10.0`）+ [lobe-mygo](https://github.com/lobehub/lobe-mygo) Native UI，配合沙箱 Windows WebView2（仅用于模板预览与订阅原文网页）
- **后端与 IPFS**：Go + 内置 [Kubo](https://github.com/ipfs/kubo)
- **工具链与发布脚本**：Bun + PowerShell

## 文档与支持

- [English README](README.md) · [完整使用指南](windows/README.md) — 日常操作、站点设置、服务集成与兼容性说明。
- [升级与恢复指南](windows/docs/safe-upgrade.md) — 安装、升级与异常恢复流程。
- [更新日志](CHANGELOG.md) — 各版本变更与未发布改动记录。
- [Logo 与品牌规范](docs/branding/README.md) — 品牌视觉说明与矢量素材。
- [贡献指南](CONTRIBUTING.md) · [Git 协作指南](docs/git-workflow.md) · [发布流程](docs/releasing.md) — 开发协作与发版规范。
- [安全政策](SECURITY.md) · [隐私政策](PRIVACY.md) · [GitHub Issues](https://github.com/puremixlab/kinpage/issues) — 漏洞反馈、隐私说明、缺陷提交与功能建议。

## 致谢

邻页（Kinpage）是基于 [Planetable/Planet](https://github.com/Planetable/Planet) 独立开发的 Windows 移植版本，感谢上游项目以及 [MyGo](https://github.com/egoist/mygo) 和 [IPFS Kubo](https://github.com/ipfs/kubo) 社区。

## 许可证

采用 [MIT 许可证](LICENSE)。保留原版 Planet 版权声明；第三方依赖与随包组件许可证见 [NOTICE.md](NOTICE.md)。
