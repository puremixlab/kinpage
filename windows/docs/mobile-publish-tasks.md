# 手机协同发布

在 Windows 邻页打开「设置 → 手机远程」，连接中继并生成配对二维码。在手机版打开「设置 → 桌面连接 → 配对桌面」，扫码并授权这台手机。也可以粘贴桌面上复制的配对链接。配对后可在手机上查看各桌面在线状态并切换。桌面可撤销某一台手机的权限，原有发布任务仍保存在桌面资料库中。

从 Windows 的编辑器、快速发布或「发布站点」发起的任务，与手机发起的任务使用桌面资料库中的同一队列。点击工具栏的「发布任务」查看来源、阶段、任务 ID 和发布结果。退出并重新打开邻页后，队列继续处理未完成的任务。手机在任务页恢复连接后继续查进度。

首次使用共享任务时，资料库在打开工作区或创建任务时写入第 5 版格式。桌面身份、文章和受理记录随资料库保存。首次写入第 5 版前，已有资料库的原始文件会备份为 `library-before-v5-*.json`。打开第 5 版资料库需要支持共享任务的 Windows 构建。

## 运行中继

中继是独立的 Go 服务。运营者为它配置一个手机和桌面都能访问的固定域名及可信证书。在 `windows/` 下编译并启动服务。

```powershell
go build -o kinpage-relay ./cmd/kinpage-relay
./kinpage-relay -listen 127.0.0.1:8781
```

将公网 HTTPS 转发到环回端口 `8781`。反向代理应保留请求路径、Authorization、桌面 ID、幂等键及 WebSocket Upgrade。对公网入口设置连接数与请求速率限制。`GET /healthz` 返回 `204`。也可以使用 `-tls-cert` 和 `-tls-key` 直接提供 TLS。中继进程维护内存中的连接表，部署时由一个实例接收桌面和手机流量。重启中继后，桌面会重新连接，手机可继续按原任务 ID 查询。

容器中的 HTTPS 反向代理可以通过私有 Docker 网络访问中继。此时中继使用 `-listen 0.0.0.0:8781 -behind-proxy`，由代理终止 TLS，容器无需发布宿主端口。

自托管用户在桌面设置中填写该 HTTPS 地址。发布方可在构建桌面程序时通过 Go 链接参数 `-X=main.remoteRelayOrigin=https://relay.example.org` 预置统一地址。这样的桌面版本中，用户在设置里启用连接后即可扫码。Windows 主动建立 WSS 连接，家庭路由器无需开放入站端口。手机从扫码得到同一个 HTTPS 地址，发布后的公开文章由站点的托管服务提供。

配对码在桌面生成，五分钟内使用一次。手机在收到回执前保留为这次配对生成的凭据，因此回执丢失后可以安全重试。桌面保存在本机验证设备用的摘要，并使用 Windows DPAPI 保护桌面连接中继的安装密钥。中继终止 TLS 并转发数据，运营者及 HTTPS 入口必须可信。中继不保存授权、文章或任务。手机使用 `POST /remote/v1/desktops/{hostId}/pair` 配对，后续访问 `/remote/v1/desktops/{hostId}/mobile/` 下面的工作区与发布任务。桌面离线时中继返回 `503`。

## 手动连接

已有直连 HTTPS 的安装仍可在手机选择「手动连接」。在 Windows 的本地 API 设置中开启服务和 Basic 认证，默认监听 `127.0.0.1:8086`。可信 HTTPS 入口转发 `/v0/mobile/*`，保留 `Authorization`、`X-Kinpage-Desktop-Id` 与 `Idempotency-Key` 请求头。

## 移动接口

- `GET /v0/mobile/workspace` 返回稳定的桌面 ID、任务协议版本和站点发布能力。
- `POST /v0/mobile/publish-tasks` 持久化文章和任务后返回 `202`。相同操作键和相同内容重试时，返回原任务及当前进度。
- `GET /v0/mobile/publish-tasks` 和 `GET /v0/mobile/publish-tasks/{taskId}` 查询任务记录。任务请求校验所选桌面 ID。
- 旧版移动端专用的站点列表和同步发文接口也接入共享队列。新版按任务 ID 查询发布进度。

任务记录了此次发布的站点 CID。配置 Kinpin 的站点在桌面读取远端快照时比对该 CID，匹配后提供核验时间和 HTTPS 文章链接。核验超时会在原任务中显示失败原因。

工作区返回 `publishImagesVersion: 1` 时支持随稿提交一张 JPEG。带图请求以 `{"markdown":"正文","jpeg":"Base64 图片"}` 作为 `content`，图片上限为 512 KiB。桌面把图片与文章放进同一个站点快照，并在发布前核对图片摘要。首次持久化带图任务时资料库升级到第 6 版，原始数据保留在 `library-before-v6-*.json`。

## 联调

从 `windows/` 运行下面的命令，将路径改为包含配对和共享任务客户端的移动仓库。

```powershell
$env:KINPAGE_MOBILE_CLIENT_DIR = 'D:\src\kinpage-mobile'
go test . -run '^TestMobileClientSharedPublishIntegration$' -count=1 -v
go test ./internal/remoteworkspace -run '^TestPairedMobileClientRecoversSharedPublication$' -count=1 -v
```

联调用移动客户端的 HTTP 和 SQLite 代码，经测试 HTTPS 连接访问 Windows 工作区。中继用例在配对和发布成功持久化后各丢一次回执。重开两端资料库后，手机用原操作键恢复原任务，桌面仍只有一篇文章和一条任务。该用例还从桌面排入一条独立任务，从手机查询两条记录，再撤销手机权限。发布执行使用测试结果。匹配 Kinpin 快照、拒绝较早快照和重启恢复核验由 Windows 发布队列测试覆盖。
