# 手机协同发布

在 Windows 邻页的本地 API 设置中开启服务和 Basic 认证。默认监听地址是 `127.0.0.1:8086`。将手机可访问的可信 HTTPS 地址配置为转发 `/v0/mobile/*`，保留请求路径和 `Authorization`、`X-Kinpage-Desktop-Id`、`Idempotency-Key` 请求头。在手机的「设置 → 桌面连接」验证后保存连接。

从 Windows 的编辑器、快速发布或「发布站点」发起的任务，与手机发起的任务使用桌面资料库中的同一队列。点击工具栏的「发布任务」查看来源、阶段、任务 ID 和发布结果。退出并重新打开邻页后，队列继续处理未完成的任务。手机在任务页恢复连接后继续查进度。

首次使用共享任务时，资料库在打开工作区或创建任务时写入第 5 版格式。桌面身份、文章和受理记录随资料库保存。首次写入第 5 版前，已有资料库的原始文件会备份为 `library-before-v5-*.json`。打开第 5 版资料库需要支持共享任务的 Windows 构建。

## 移动接口

- `GET /v0/mobile/workspace` 返回稳定的桌面 ID、任务协议版本和站点发布能力。
- `POST /v0/mobile/publish-tasks` 持久化文章和任务后返回 `202`。相同操作键和相同内容重试时，返回原任务及当前进度。
- `GET /v0/mobile/publish-tasks` 和 `GET /v0/mobile/publish-tasks/{taskId}` 查询任务记录。任务请求校验所选桌面 ID。
- 旧版移动端专用的站点列表和同步发文接口也接入共享队列。新版按任务 ID 查询发布进度。

任务记录了此次发布的站点 CID。配置 Kinpin 的站点在桌面读取远端快照时比对该 CID，匹配后提供核验时间和 HTTPS 文章链接。核验超时会在原任务中显示失败原因。

## 联调

从 `windows/` 运行下面的命令，将路径改为包含共享任务客户端的移动仓库。

```powershell
$env:KINPAGE_MOBILE_CLIENT_DIR = 'D:\src\kinpage-mobile'
go test . -run '^TestMobileClientSharedPublishIntegration$' -count=1 -v
```

该测试用移动客户端的真实 HTTP 和 SQLite 代码，经可信的测试 HTTPS 代理访问 Windows 本地 API。代理在桌面受理后丢弃首次回执。重开两端资料库后，手机用原操作键恢复原任务，桌面仍只有一篇文章和一条任务。测试还从桌面排入一条独立任务，并从手机查询两条记录。发布执行使用隔离的测试结果。匹配 Kinpin 快照、拒绝较早快照和重启恢复核验由 Windows 测试覆盖。
