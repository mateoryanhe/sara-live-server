# Agent 任务上下文（处理任务前先读）

> 本目录 + `.cursor/rules/` 存放运维、约定、事故备忘。

## 规则索引（`.cursor/rules/`）

| 文件 | 内容 |
|------|------|
| [workspace-safety.mdc](../rules/workspace-safety.mdc) | **本机误删、Git push、代码恢复**（2026-08-28 事故） |
| [git-release-tags.mdc](../rules/git-release-tags.mdc) | **发版 Git tag 命名** `vYYYY.MM.DD`（如 `v2026.10.30`） |
| [go-build-output.mdc](../rules/go-build-output.mdc) | Go 编译 `-o` 路径，勿生成 `...` 目录 |
| [go-xrpool-async.mdc](../rules/go-xrpool-async.mdc) | Go 异步须 `xrpool.AddWithRecover`，勿裸 `go func` |
| [go-user-exists.mdc](../rules/go-user-exists.mdc) | 按 userId 检查存在：统一 `FindUserInfoByUserId` |
| [server-safety.mdc](../rules/server-safety.mdc) | 远程/数据库删除须问用户；**发版须用户同意** |
| [flutter-push-subscribe.mdc](../rules/flutter-push-subscribe.mdc) | Flutter：PushBus 上 **Repository 与 ViewModel 各自订阅**（勿中心 revision 转 UI） |
| [read-agent-notes.mdc](../rules/read-agent-notes.mdc) | 任务前必读入口 |
| [dual-repos-yuliao-sara.mdc](../rules/dual-repos-yuliao-sara.mdc) | **双仓** yuliao ↔ sara-live-server；日报须两仓 git 核对 |
| [daily-report.mdc](../rules/daily-report.mdc) | 日报/周报格式（含 `[yuliao]` / `[sara-live]`） |
| [project-sara-live-server.mdc](../rules/project-sara-live-server.mdc) | 本仓定位（直播主仓） |

## 姊妹仓语聊（yuliao）

- 目录 `D:\company-code\yl`，远程 `mateoryanhe/yuliao`；语聊测试发版见该仓 `pub-tool/DEPLOY.md`

### 双仓改代码约定（2026-11-19，用户）

- **直播 / 语聊各开独立对话**；默认**只改当前 Cursor 工作区对应仓库**的代码与 CMS。
- **不要**在未点名时顺手改姊妹仓、不要默认双仓同步 diff。
- 仅当用户明确说「yl 也改」「语聊也改」「两个仓都改」等，才去另一目录改代码。
- 日报/周报、只读核对另一仓 `git log`/`status` 仍可按 `dual-repos-yuliao-sara.mdc` 做，不算改代码。

## SSH

| Host | 用户 | 用途 |
|------|------|------|
| `直播测试服` | ec2-user @ 54.241.124.37 | Go、MariaDB |
| `直播正式服` | ec2-user @ **54.177.166.38**（2026-10 迁移；勿改回 52.9.70.64） | 正式 Go / CMS 部署 |
| `直播审核服` | ec2-user @ **18.144.161.229**（`~/.ssh/config` 别名；旧记 18.144.165.177 已失效） | 审核专用（~1GB RAM） |
| `直播测试服-h5` | h5-live @ 54.241.124.37 | H5/SFTP |
| `语聊测试服` | ec2-user @ **63.185.66.53** | 语聊测试（私钥 `D:\root\yuliao.pem`） |

### SSH 密钥与连接方式

- OpenSSH 已在 `C:\Users\hw\.ssh\config` 配置主机别名；查询日志时优先直接使用 `ssh 直播测试服`、`ssh 直播审核服`、`ssh 直播正式服`、`ssh 语聊测试服`，不要改用 IP 绕过别名。
- 直播相关 OpenSSH 别名使用私钥 `D:\root\1v1.pem`；**语聊测试服**使用 `D:\root\yuliao.pem`。
- PuTTY 部署脚本使用测试服密钥 `D:\tools\ppk\live-test.ppk`；仅运行既有 `plink.exe` / `pscp.exe` 脚本时使用该 PPK。
- 只读日志查询无需再次询问；部署、重启、删除和数据库写操作仍按 `server-safety.mdc` 执行。
- **正式服 IP（部署脚本）**：`pub-tool/go-prod/config.bat` 与 `pub-tool/cms-prod/config.bat` 的 `REMOTE_HOST=54.177.166.38` 为用户确认值，Agent **不得**擅自改回旧 IP。

## 热重启 / restart.bat（2026-10-12）

- **Go**：阶段一满 `hotRestartFlushTimeout` 后 `RestartAllServer`（`waitHotRestartPhase1` 固定等待）；自 `PrepareRestart` 起旧进程后台**持续**排空 stat/tracking 队列并 `syndb.FlushShutdownOnce`（队列曾空仍会循环，直至退出前 `stop`）；**阶段二**在子进程 `HotStart` 后 gproc 上报 `hot_restart child startup ok`，父进程再计 `hotRestartExitTimeout`；成功/失败写 `hot_restart RestartAllServer ok|failed`。
- **restart.bat**：子程序放在 `:xr_restart_main` 之前（避免 `goto wait_hot_loop` 后 `call :label` 失败）；热重启等待 = `flush + HOT_FORK_GRACE(默认90s)`；`detail.log` 出现 `hot_restart RestartAllServer ok` 且 PID 变化即可成功（不必双进程常驻）；远程探测必须用 `echo 'XR_HR_SIG|yes'`，**禁止** `echo XR_HR_SIG|yes`（会管道到 `yes` 命令死循环）；冷启 fallback 时若已有双进程只 SIGTERM 旧 PID；提审/正式 `config.bat` 需 `SSH_HOST_KEY`。
- **deploy.bat**：打包目录用 `temp_deploy_%RANDOM%` 避免 file-lock 时误打旧 `config.yaml`（曾把正式配置打到提审服）。
- **提审服 1GB**：CPU 长期 100%、syndb 仅 `force_wait` 时，fork 可能极慢或失败，脚本会等满再冷启；正式服资源充足时以热重启为主。
- **2026-10-12 热重启卡死**：`tracking.drainTrackingQueue` 空队列时 `default:break` 只跳出 `select` 导致忙等，`PrepareRestart` 同步调用后阶段一永不结束；已改为 `drainTrackingTQueue` 与 stat 一致。
- **2026-11-11 热重启双进程窗口开播丢场次**：正式服 `03:31:33` `RestartAllServer` → `03:31:40` child ready；主播 `1006615` 在 `03:31:39` `startLive` 写出 `live_records.id=2120358770352603136`，但接管后的进程内存 `live_rooms.live_record_id=0`。此后 `reportLiveStartStatus` 因 `LiveRecordId==0` 直接 success、不累加时长；`05:35:21` `stopLive` 返回 `liveRecord:null`，`end_time` 一直 NULL、`total_live_duration=0`。根因：fork 后父子短暂并存，开播落在即将退出的旧进程，新进程未继承该场次绑定。
- **补绑（防下次）**：仅主播主动上报时补绑——心跳（`authId==roomId`）与 App `stopLive`；观众心跳、超时下播、机器人下播不补。查 `live_rooms` + 该主播最新未结束 `live_records`，校验后补回内存并 `addTask`；心跳单房间最多查库 20 次，下播补绑不计入。见 `module/liveroom/recover_live_record_id.go`。
- **Sofie 标题列表/打开**：`browseTitles` 应答、`openTitle` 请求用 `titleCode`（旧接口仍为 `gameCode`），避免 JSON 字段含 game；见 `BrowseTitles`/`OpenTitle` + sofie DTO。
- **Sofie OpenAPI / Apifox**：文档从旧 `/game/*` **`$ref` 克隆**；仅改 operation 树不够（body 仍指向 `AppGameStartReq.gameCode`）。`api/sofie/openapi.go` 会对 `browseTitles`/`openTitle` **解引用并克隆** schema、`gameCode→titleCode`、文案去 game/游戏，并 prune 未引用 components。Apifox 须从本地 `sofieOpenapiPath` **重新导入**才更新。
- **Mivya App 接口**（2026-12-01）：`go-src/api/mivya/`，URL `POST /mivya/{模块}/{动作}`。模块名、动作名与旧 App、Sofie 都不同（如邮箱登录 `POST /mivya/door/logOnByMailbox`），由 `gen_sofie.py` 一并生成。本地 Apifox 用 `mivyaOpenapiPath` / `mivyaSwaggerPath`，不进测试/审核/正式配置。
- **Roveya App 接口**（2026-12-17）：`go-src/api/roveya/`，URL `POST /roveya/{模块}/{动作}`。模块名与 Sofie/Mivya/旧 App 均不同（如 `gate` / `stagehouse`）；动作名为 Mivya 动作的 `rv` 前缀变体（如 `rvLogOnByMailbox`），同义 Sofie 动作冲突时追加模块名。`python gen_sofie.py` 一并生成；本地 Apifox 用 `roveyaOpenapiPath` / `roveyaSwaggerPath`。**Mivya ↔ Roveya 对照 MD**：`go-src/api/MIVYA_ROVEYA_MAPPING.md`（`python go-src/api/sofie/gen_mivya_roveya_md.py`）。
- **仪表盘客户端 App/H5**：仅按注册时 `X-Platform` 落库的 `register_client_platform`（`web`→H5，`android`/`ios`→App）分桶充值/登陆；空/未知不计入。**不再**回落 `register_promotion_platform` / `accounts.channel`。历史已写入的日统计不自动重算。
- **live-hot-restart-gw（18900）**：与主 Go **独立**；`go-prod/deploy.bat` **不**编译/上传/启停 gw（改用 `deploy-hr-gw.bat` / `restart-hr-gw.bat`）。`/hotRestart` 无进程时 `sudo start.sh` 冷启，热重启连不上时可 fallback 冷启；`/coldStart` 强制冷启。`config.json` 需 `coldStartScript`（同 xgameserver/start.sh）。**进程探活**：默认每 **3s** `pgrep`，连续 **3 分钟**无 `xr-game-server` 则自动冷启。冷启后若配置 `mysqlDSN` 写入 `process_down_logs`。**正式服**（2026-10-27）：`mysqlDSN` → `127.0.0.1:14501/live_prod`。停 gw 勿用 `pgrep -x`（`comm` 截断），用 `pkill -f live-hot-restart-gw`。
- **分享下载 shareCode**：`getUserInfo.shareCode` = 文案 + `\n` + `Invite Code: {邀请码}` + `\n` + 短链 `https://{官网域名}/dl`；`GET /dl` 免登录 **302** 到官网 assets 当前最大 APK（成功时埋点 `share_short_link_click`）。CMS「分享下载文案」可预览/复制最终文案（邀请码占位 `YOUR_INVITE_CODE`）；趋势在埋点「下载量」Tab「分享短链点击」。
- **Sofie 分享下载**（2026-11-24）：CMS「推广 → Sofie分享下载」单行配置（同 Sara 分享页）；表 `sofie_share_app_download_cfgs` 通常一行（`packageName` + Google Play + 文案）。Sofie App：`getUserInfo.shareCode` / `lookupApkDownload` 读该行；短链 `/dl/sofie` 或 `/dl/p/{packageName}` → **302 Google Play**。
- **Sofie 官网部署**（2026-10-27）：CMS「配置部署 → Sofie官网部署」`/config/sofie-official-site-deploy`；独立站点 `siteKey=sofie-official-site`、前缀 **`/sofie-site`**（勿用 `/sofie`，与 Sofie App API `/sofie/...` 冲突）、默认目录 `/home/ec2-user/cdn/sofie-official-site`、示例域名 `sofielive.net`。保存映射可上传 **pem+key**（multipart `saveOfficialSiteDeployCfgUpload`），证书落到 `/home/ec2-user/ssl/site-tls/sofie-official-site/` 并写入 `domain_site_mappings`，立即用于该域名 HTTPS。
- **纯 Host→证书**（2026-10-27）：CMS「Host证书映射」`/config/host-tls-mapping`；表 `host_tls_mappings`（仅 Domain+Cert+Key，**无静态目录**）。证书目录 `/home/ec2-user/ssl/host-tls/`；SNI：精确 Host → 单级泛域名 `*.example.com` → 静态站证 → `config.yaml` 默认证。`*.sofielive.net` 匹配 `v1.`/`api.` 一级子域，不匹配 apex / 多级。与「域名映射」同 Host 互斥。
- **Sofie 隐私政策**（2026-10-27）：CMS「Sofie隐私政策」`/config/sofie-privacy-policy`；表 `sofie_privacy_policy_cfgs`（含 `packageName`）。`POST /sofie/boot/loadConfig`：请求头 `X-App-Package` 与配置包名一致时下发 Sofie 配置（单字段空则回落 Sara）；否则回落「隐私政策」`privacy_policy_cfgs`。旧 `GET/POST /sysInfo/cfg` 仍走 Sara。
- **审核码生成**（2026-10-27）：CMS「前端配置 → 审核码生成」`/config/audit-code`；表 `audit_code_cfgs` 单行覆盖；`crypto/rand` 数字+字母（与 CMS 随机密码同字符集,去易混淆）；`POST /liveRoom/reportAnchorCode`（Sofie `/sofie/studio/submitHostCode`）每次读库校验，无缓存；库空时兼容旧码 `971200`。
- **2026-10-25 正式服宕机（~08:11–09:13 UTC）**：access `08:11:30` 后中断，`09:13:15` 冷启 PID 634870；**非双进程**。
  - **发版**：`10-24 07:41 UTC`（北京 15:41）`deploy`+热重启成功（采样间断、内存 207→140），对齐本地提交 **`6c990432`**（游戏 CMS/shelf/login·充值分渠道统计等）。**泄漏发生在该版本上**。
  - **泄漏**：`13:20 UTC`（北京 21:20）起 proc_mem ~20MB/min 涨（流量高峰 hour13≈2.9 万请求；CMS authId=17 在刷游戏统计）；`15:40 UTC` 磁盘再次覆盖二进制但 **access 无 hotRestart**（进程未换码）；`15:42` **CPU 钉死 ~85–92%**；过夜 **7.4GB / 系统内存 98%**，次日 08:11 死。
  - **恢复**：09:02 热重启 refused；gw 仍是 Oct15 旧进程故冷启 fallback 未生效；09:11 SSH 人工拉起。stdout→`/dev/null`，detail 11:40 重建。
  - **根因（2026-10-26 已发正式服）**：仪表盘秒级滑动 `start/end` + Go `PermanentRowCache` custom key → 永久堆积 ~26k 点切片。已发：Go custom 不缓存 + TTL；CMS 默认不传起止时间；`start.sh` shebang 用 `\x23\x21`；gw `pkill -f`。发版后 Go PID 675762、gw 676196、CMS `cdn/cms` 已更新。

## 审核服 MariaDB（2026-08-28）

- **机器**：1 vCPU / ~957MiB RAM / 30G 盘；已加 **512MiB swap**（`vm.swappiness=10`）
- **MariaDB 10.11**，配置 `/etc/my.cnf.d/99-sara-live-review.cnf`
- **端口** `13307`，仅 `127.0.0.1`；库 `live_db`；root 密码与测试/dev 一致
- **内存**：`innodb_buffer_pool_size=96M`，`max_connections=20`，`performance_schema=OFF`，无 binlog
- Go 连接串（与 dev 同格式）：`mysql:root:***@tcp(127.0.0.1:13307)/live_db`

## 语聊测试服（2026-11-13 从直播正式服克隆）

- **机器**：`语聊测试服` ec2-user @ **63.185.66.53**（eu-central-1），~957MiB RAM / 30G 盘；私钥 `D:\root\yuliao.pem`
- **Go**：`/home/ec2-user/xgameserver/`（二进制+`start.sh`+`GeoLite2` 自正式服）；`config.yaml` snowflake **`id: 5`**（勿与测/审/正 2/3/4 冲突）；`goPool.size=80`；日志 `rotateSize` 已缩小；`setcap cap_net_bind_service` 绑 443
- **MariaDB**：端口 **`13307`** / 库 **`live_db`**（lowmem 配法同审核服）；数据来自正式服 `live_prod` dump
- **R2**：`upload_resource_cfgs.s3_key_prefix=yuliao`（桶 `1v1`，公域仍 `cdnr2.saralive.net`）；对象从 `prod/` 复制到 `yuliao/`（约 2732 个；R2 须 `aws s3 sync --copy-props none`，失败对象再用 `s3api copy-object --metadata-directive COPY` 补齐）
- **校验**：本机 `GET https://127.0.0.1/sysInfo/cfg` → `code=0`；域名/DNS/安全组未改，外网访问需另配
- **注意**：`domain_site_mappings` 里 `w.sofie.net` 原 `root=/home/ec`（截断）已改为 `/home/ec2-user/cdn/extra-domain-042c51f984bb5033`；正式服 `/tmp` 临时包与 `yuliao.pem` 已清

## 正式服 MariaDB（2026-10-12）

- **机器**：4 vCPU / ~7.6GiB RAM / 4GiB swap；Go 单进程 `/home/ec2-user/xgameserver/xr-game-server`
- **MariaDB 11.4**，配置 **`/etc/my.cnf.d/99-sara-live.cnf`**（改前备份同目录 `99-sara-live.cnf.bak.*`）
- **端口** `14501`，仅 `127.0.0.1`；库 `live_prod`
- **内存/连接**：`innodb_buffer_pool_size=1280M`，**`max_connections=120`**（2026-10-12 自 80 上调，为 Go 热重启双进程留余量）；Go `database.default` **`maxOpen=40` / `maxIdle=20`**

## 服务器磁盘与 /tmp（2026-09-18）

- 审核服 **`/tmp` 为 tmpfs ~479MB**，测试服 **`/tmp` 为 tmpfs ~457MB**；压缩包与解压目录同时存在时很容易写满
- 大文件/压缩包：用 **`/home/ec2-user/staging`** 中转，解压到目标如 **`/home/ec2-user/cdn/images`**
- 根盘 `/` 约 30G，剩余空间充足；**不宜扩大 /tmp**（受内存限制，扩了易 OOM）
- Go/CMS 的测试、审核、正式发版脚本均走 staging，解压为非交互模式，并在成功、失败或中断时清理远端包和临时目录
- Go 进程内 CMS 大文件上传（官网/APK 分片、各静态站 zip 等）走 **`core/uploadstaging`**，默认 **`/home/ec2-user/staging/{official-site-file-upload|cms-deploy-zip}`**；可用环境变量 **`SARA_UPLOAD_STAGING_ROOT`** 覆盖（与 pub-tool `REMOTE_STAGE` 对齐）
- CMS 的 `D:\root\cms` 位于 Vite 项目根目录之外，必须保持 `emptyOutDir: true`，避免旧 hash 资源累积进发版包

## 审核服 cdn/images 被秒清（2026-08-31）

- **现象**：解压/还原 `/home/ec2-user/cdn/images` 后约 1 分钟内变空（非人工 `rm`）。
- **根因**：CMS/日志导出清理与上传资源**共用** `storage_path`，按 mtime 扫目录误删。
- **修复（2026-09-01）**：统一 `module/fileexport`；每个导出文件 `xrtimer.AddOnce(TTL)` 定点删除；前端 `deleteExport` 主动删并取消 timer；**不再扫目录**。重启丢 timer 可接受。
- **解压注意**：包内路径是 `images/...`，应解到 `/home/ec2-user/cdn/` 或用 `staging/restore-review-images.sh`。

## 任务栏一键部署（Win11）

- 入口用 **ASCII** 脚本：`go-test/deploy.bat`、`cms-test/upload.bat`（勿把中文 `一键部署.bat` 编进 launcher，cmd 编码会乱码）
- `taskbar-launcher` 用 `cmd /k`：结束后窗口保持打开，方便看成功/失败；发版 bat **无 pause**（不必回车，关窗即可）
- 已去 pause：`go-test`/`go-prod`/`go-review` 的 `deploy.bat`、`cms-test/upload.bat`，以及对应 `一键部署.bat`
- 固定：`pub-tool/go-test/pin-to-taskbar.bat` 或 `pub-tool/pin-all-taskbar.bat`，再拖桌面快捷方式到任务栏

## 本地 Go / CMS（2026-09-07，2026-11-20 双仓端口）

- **MariaDB**：`pub-tool/mariadb-local/create-docker.bat` → `sara-live-mariadb` **3391**（语聊 yuliao 用 **3390** 另一容器）；两仓 DB：`yl\pub-tool\mariadb-local\start-both-db.bat`
- **Go**：`pub-tool/go-local/start.bat` — **9443**（yuliao 为 9444）；`config/local` → `127.0.0.1:3391`，`server.id: 2`
- **CMS**：**5174**，`/local-api` → `9443`
- **时间展示/日筛选**：`cms/src/utils/server-datetime.ts`（UTC+0）

## 2026-08-28 代码丢失（摘要）

- **原因**：清理 `go-src/.../` 误用 `rd /s /q`，路径转义错误，永久删除 `.git` 与大量源码；回收站无备份。
- **恢复**：GitHub reset 到 `0abdb09` + Cursor History + 聊天记录重做 8 个 commit + 未提交改动。
- **教训**：见 `workspace-safety.mdc`；**做完务必 `git push`**。

## 游戏活动配置（2026-11-11）

- CMS：前端配置 → **游戏活动配置** `/config/game-activity`
- 表 `game_activity_cfgs`：`button_icon`（可上传）、`game_list_url`（可填）
- CMS 接口：`/gameActivity/getGameActivityCfg`、`/gameActivity/saveGameActivityCfg`
- App（路径**不含游戏字眼**）：`POST /activity/getRoomActivity`（需登录，body `roomId`）→ `buttonIcon` / `listUrl` / `itemId`
  - Sofie：`POST /sofie/campaign/fetchRoomActivity`
  - `itemId`：房间推荐上架第一条；无则上架列表（sort desc）第一条（值为第三方编码）

## 通话重推来电（2026-11-11）

- App：`POST /call/repushIncomingCall`（需登录）；Sofie：`POST /sofie/session/repushIncomingInvite`
- 查活跃订单中「呼叫中」且 `receiverId=当前用户` 的最新一单 → 再推 WS `LiveRoomCallRequest`；响应同步带回推送字段（`calling=false` 表示无人呼叫）

## Firebase 推送配置（2026-11-11）

- CMS：前端配置 → **Firebase推送** `/config/firebase-push`
- 表 `firebase_push_cfgs`：`enabled`；1v1 主播离线：`offline_call_title` / `offline_call_body` / `offline_call_icon`
- 默认文案：标题 `Incoming video call`，正文 `{nickname} is calling you`；图标空=App 默认
- FCM 凭证复用「Firebase登录」`firebase_cfgs` 服务账号（本页不存密钥）
- CMS 接口：`/firebasePush/getFirebasePushCfg`、`/firebasePush/saveFirebasePushCfg`

## 归因数据上报配置（2026-11-11）

- CMS：系统配置 → 基础配置 → **归因数据上报** `/config/attribution-report-cfg`
- 表 `attr_report_cfgs`：`base_api`（只填主机，如 `https://cdntk.showsme.click`）、`secret_key`（→ body `api_token`）、`report_enabled`（总开关默认开，关则不打任何 TJ）
- 上报固定拼路径：`{baseApi}/tj/api/accept.php`
- 业务通用方法：`attrreport.PostAccept(ctx, payload)` / `PostAcceptAsync`（xrpool）；未配置或总开关关则跳过
- 所有事件必带：`event_time`（Unix 秒/UTC）、`country`（ISO alpha-2 如 `ID`；注册国→登录国→IP Geo，解析不到空串）、`accept_language`（`X-Language` 优先否则 `Accept-Language`，可空；注册写入 `user_register_url_attrs.accept_language`，首充 Purchase 复用）
- CMS 接口：`/attrReportCfg/getAttrReportCfg`、`/attrReportCfg/saveAttrReportCfg`

## 注册 URL 归因 registerAttr（2026-11-11）

- 表 `user_register_url_attrs`（主键=userId，syndb；有 `registerAttr` 或上报流程写入时入库，type/ch/tjuserid 可全空）
- Find：缓存命中（含负缓存 `PublishRow(nil)`）不打库；库无记录写 `nil` 占位防穿透；Save/Publish 真实行会覆盖负缓存
- 字段：`type`（`pwa`/`h5`/`apk`）、`ch`、`tjuserid`
- 前端（可选）：`deviceInfo.registerAttr: { "type":"h5", "ch":"123", "tjuserid":"456" }`
- 注册：**新用户一律** `PostAccept(CompleteRegistration)`；未带 `registerAttr` 时 type/ch/tjuserid 空串仍 POST；带了对象则按字段入库（tjuserid 可空）
- CMS 用户详情「基本信息 → 用户归因」：`registerUrlAttr`（type/ch/tjuserid）+ 既有 `promotionAttribution`
- 普通用户充值到账：`RechargeGoldArrivedEvent` → `PostAccept`；首充 `Purchase`；非首充 `Recharge`（CMS「充值事件上报」`recharge_event_enabled` 默认关，仅 Recharge 受控）；`type` 非空；排除币商/白名单；带 `currency`/`value`
- 首充 Purchase、非首充 Recharge、充值超时 InitiateCheckout 上报前：`accept_reported` 仍为否且 `type` 非空时，先再打一次 CompleteRegistration，成功后才把标记置真

## module/stat 队列（2026-09-04）

- 无界 `gqueue` + `event.HotStart` 后 `xrtimer` 每秒非阻塞拉空；生产端只 `Push`，校验在消费端
- 登录：`SetLastLoginTime` 同步；日/周/月统计入队
- 观众：`gameevent.ValidAudienceEvent`（`join_room` Pub）
- 热重启：`PrepareRestart` 排空 + `hotrestart.RegisterStatQueueFlush` 与 syndb 同阶段刷盘
- **H5推广日统计 H5下载APK量**（2026-11-04）：`h5_download_apk_count` **仅** `lookupApkDownload`/`getApkDownloadUrl` 命中渠道包时 +1；`reportH5Download` 只计埋点 `h5_download`，避免同一次点击 +2

## 本机 Windows 断网排查（hw 开发机，2026-11-04）

- **现象**：上不了网；2026-11-04 13:49 系统日志 **Tcpip 4231**（临时 TCP 端口耗尽）；13:54 有线短暂断开；用户重启后恢复。
- **自动采样**：登录后 `HKCU\...\Run` → `SaraLive-TcpConnWatch`，脚本 `pub-tool/run-tcp-watch-on-logon.ps1`（每 60s × 60min）。
- **日志目录**：`C:\Users\hw\Logs\tcp-watch\`，文件 `tcp-yyyy-MM-dd-HHmmss.log`；手动：`pub-tool/watch-tcp-connections.ps1`。
- **用户再报断网时**：先读该目录**事发时段**最新 log（看 `WARNING` / Top 进程，常见 **xray/v2rayN**）；并对照 **事件查看器 → 系统 → Tcpip 4231、DNS 1014**。
- 计划任务因无管理员权限未创建；关闭自动采样：`Remove-ItemProperty HKCU:\...\Run -Name SaraLive-TcpConnWatch`。

## 货币流水 reason 多语言（2026-09-08）

- 文案：`constants/currency/reason_text.go`（zh-CN / zh-TW / en / id；其它语言回落 en）
- App：`POST /userInfo/getCurrencyLog` 返回 `reason` + `reasonText`（按请求头 `Accept-Language`）
- CMS：列表同理；axios 自动带当前界面语言的 `Accept-Language`；异步导出 payload 带 `lang`


- 验证码发信走 **AWS SES**（`ses.SendEmail`）
- CMS 表 `cf_email_cfgs`：enabled / region / accessKeyId / secretAccessKey / fromEmail（发件身份须已在 SES 验证）
- 入口：`POST /auth/sendEmailCode`、`POST /auth/emailLogin`（免鉴权）、`POST /auth/bindEmail`（需登录）
- 渠道 `EmailChannel=7`；绑定写 `user_exts.email`
- 占用规则：仅看未注销账号（EmailChannel open_id 或已绑定 email）；注销即释放；UnCancel 再检查邮箱
- `user_exts.email` → userId 走 `emailUserIdCacheMgr`（绑定 Publish / 注销 Invalidate）
- 验证码：发信成功写入 `emailVerifyCodeCache`（5 分钟）；登录/绑定校验后删除；调试码 `981200`
- 发信限流（双 gcache，不入库）：`emailSendCooldownCache` 1 分钟；`emailSendDailyCache` 每日 10 次、TTL 到本地 0 点
- 菜单：配置 → Amazon SES邮件（路由仍为 `/cfEmail`）

## 工会菜单分组（2026-09-07）

- 运营 → 工会管理 拆三层：`基础管理` / `账号权限` / `数据流水`
- 权限树 `PERMISSION_MENU_TREE` 同步嵌套；页面 module 名不变（已授权角色无需改库）
- `GuildManagement` 菜单文案改为「工会列表」（避免与父级「工会管理」重复）

- 渠道 `CoinMerchantChannel=8`；`UserTypeCoinMerchant=6`（不参与系统统计）
- 账号仍走 `accounts` + `user_infos` 缓冲；用户名=`open_id`，密码 MD5 存 `accounts.password`
- CMS：用户管理 → 币商；接口 `/coinMerchant/*`（列表/新建/重置密码/注销）
- App 登录：`POST /auth/coinMerchantLogin`（免鉴权；username+password；不自动注册；token=`userId.token`）
- 充值档位：表 `coin_merchant_recharge_cfgs`（name/USD price/gold/status）；写库后整体刷 `atomic` 上架缓存；CMS 在「充值会员 → 币商充值档位」
- App 查档位：`POST /coinMerchantRechargeCfg/coinMerchantRechargeCfgListForApp`（需登录，仅上架缓存）
- App 币商渠道下单：`POST /rechargeOrder/createCoinMerchantChannelRechargeOrder`（需登录+`UserTypeCoinMerchant`；`cfgId`+`currencyCode`；`payChannel=4`；`source=6` 币商；无首充加赠；支付由 `ChannelPayProvider` 出 payUrl，成功后 `CompleteChannelPayOrder`）
- 订单 `source`：`1`安卓 / `2`后台 / `3`H5（body 未传时默认） / `5`苹果 / `6`币商；与 `payChannel`（支付回调通道）分开
- App 渠道建单：`POST /rechargeOrder/createChannelRechargeOrder`（**需登录**；可选 `payPhone`、`source`：0/空=H5，1=安卓，5=苹果）
- 付款人资料 get/save：**需登录**（`getChannelPayUserProfile` / `saveChannelPayUserProfile`，userId 取 token）；CMS 测试仍走 `getChannelPayUserProfileForTest` / `createChannelRechargeOrderTest`
- 轮询成功：`POST /rechargeOrder/checkRechargeOrderSuccess`（与普通充值相同）
- App 转赠金币：`POST /gold/transferGold`（仅币商；`targetUserId`+`amount` 最多2位小数；扣币商加目标用户；流水 reason 32转出/33收入）

- 优先读请求头 `CF-IPCountry`（如 `US`），无效/`XX`/`T1` 再回退 GeoLite；入库存 **ISO 简码**；CMS 展示中文/英文名

## 国家静态表（2026-09-12）

- 包：`go-src/constants/country` — 全量 ISO（约 250，含 `EU`/`TW`）；字段 `Code` + `NameEn` + `NameZh` + `FlagIcon`(文件名)；完整路径 `RelPath(code, version)` → `country-flags/{version}/{code}.png`
- 国旗生成：`pub-tool/country-flags/`（本地生成 PNG，**无上传脚本**）
- CMS 发布：`CountryFlagDeployManagement`（平台与资源）→ zip → `upload.SaveUploadedFileBytes`（与头像同一 storagePath/S3）→ `country-flags/{version}/{code}.png` → 入库 → 清旧 version；App URL=`GetUrlByName`
- IP 定位：注册/登录入库 `accounts.register_country` / `login_country` 存 **Code**；CMS 用户列表/详情展示 `NameZh / NameEn`（`country.FormatZhEn`）
- HaiPay 选型：`country.HaiPayRegionCodes` 唯一白名单；App `fiatCurrencyListForApp` / CMS `haiPayRegionList` 返回 `currencyCode(=Code)` + `nameEn` + `nameZh` + 国旗 `icon`

## Flutter / Android 本机工具链（2026-09-07）

- 根目录：`D:\tools`
  - Flutter 3.47.2：`D:\tools\flutter`
  - JDK 17（Temurin，打 APK 用，勿用本机 JDK 25）：`D:\tools\jdk-17`
  - Android SDK：`D:\tools\android-sdk`（platform 34/35/36、build-tools、NDK 28.2）
- 中国镜像：`PUB_HOSTED_URL=https://pub.flutter-io.cn`，`FLUTTER_STORAGE_BASE_URL=https://storage.flutter-io.cn`
- 会话加载：`. D:\tools\env-flutter.ps1` 或 `D:\tools\env-flutter.bat`（会把 `127.0.0.1:port` 代理补成 `http://`）
- **工程内脚本**（仅 Win，`scripts/` 可入库）：
  - 环境：`flutter-client/scripts/env/` — `config.bat` 填路径；`setup.bat` / `setup.bat install`
  - 打 APK：`flutter-client/scripts/apk/build.bat`（`release` 默认 / `debug`）或双击 `一键打包.bat`
- 重装脚本：`D:\tools\install-flutter-android.ps1`；补包：`D:\tools\install-android-packages.ps1`
- App 工程：`flutter-client/`（源码已入库；`build` / `.dart_tool` 等仍 gitignore）
- Web 本地：`flutter-client\start-web.bat` 或 `pub-tool/flutter-local/一键启动.bat`（`flutter run -d chrome`）
- **推送规则**：`PushBus` 上 **Repository 与 ViewModel 各自订阅**（失效缓存 / 刷 UI）；见 `.cursor/rules/flutter-push-subscribe.mdc`、`lib/sara_live_core.dart` §6
- **多语言（2026-10-16）**：`flutter-client/lib/l10n/` — ARB `app_en.arb` / `app_zh.arb`，改文案后 `flutter gen-l10n`；UI 用 `AppLocalizations.of(context)` 或 `context.l10n`；切换与持久化 `LocaleController`（「我的 → 语言」）；新增 key 须中英各写一条
- **客户端缓存分层（2026-09-10，约定）**：两类分开，勿混用
  - **API 接口数据**：业务 KV（`CacheKey`：`user:{id}:…` / `global:…`）；内存 L1 + 可选磁盘 L2（Hive/文件 JSON 等，设计待定）；推送/登出要打穿失效
  - **文件资源**（图片、礼物动画等 URL 文件）：**统一用同一套文件缓存插件**（`flutter_cache_manager`；图片可用 `cached_network_image` 等基于它的封装，共用/配置同一 CacheManager 实例，勿再拆第二套磁盘文件缓存）
- **礼物全屏特效（2026-11-05）**：测服礼物 mp4 **几乎全是腾讯 VAP**（mp4 内含 `vapc` JSON：`rgbFrame`/`aFrame`）。必须用 `flutter_vap_player` 播放；勿用普通 `video_player` 整帧播放（会把 Alpha 灰模也显示出来）。无 `animation` 的礼物**不进全屏队列**（公屏仍可显示 icon）。预览页：`GET /gift/assetPreview`
- **App 统一事件总线（2026-09-10）**：`AppBus`（`lib/core/bus/`）；`AppLifecycleBusEvent`（`started`/`paused`/`resumed`）+ `WsBusEvent`；`started` sticky。冷启动：`BusinessObjectCache.bindAppLifecycle` 订 `started` → `clearAll()`（L1+L2）；`AppScope.create` 在 publish `started` 前也会 `await clearAll()`。勿再拆 PushBus/AppEventBus
- 注意：本机 `HTTP_PROXY` 若无协议，sdkmanager 会挂；VS 未装不影响 Android APK

## CMS 本地启动（2026-09-07）

- 脚本：`pub-tool/cms-local/start.bat`（或 `一键启动.bat`）
- 目录：`cms/`，`npm run dev`，http://127.0.0.1:5174（yuliao CMS 为 5173）
- API：`.env.development` → `/local-api` 代理到 `9443`

## 直播间 1v1 通话充值门槛（2026-09-07）

- `liveRoomCall`：**暂不**校验累计充值满 10 USD（`CanInitiateLiveRoomCall`）
- `AllowCallIcon`：**语聊** `category=5` 恒 `false`；**秀场/游戏** `category=1|2`：普通主播或私聊「不接受任何人」→ `false`，否则 `true`（不校验充值）；**其他分类**：Web 跳过充值 / 累计充值门槛 + `canInitiateLiveRoomCallBase`
- **游戏房下播**：与秀场相同，仅走 `stopLive`（`live_record_id=0`、结束场次、清观众缓存、广播下播）；**不解散** `live_rooms`。主播下播后观众在 App 内继续玩游戏由客户端处理；服务端 `appGameStart` 仍可按 `roomId` 写 `game_live_room_id`，下注 `live_record_id` 可为 0。
- 秀场 `source=1` 视频通话扣费与 `source=3` 对齐：不扣门票；普通观众(`userType=0`)可用 **直播配置** `oneToOneDailyFreeSeconds`（默认 30s/主播/天）后再按分钟扣费
- 代码默认常量：`LiveRoomCallMinTotalRechargeUSD = 10`（无配置行或未落库时）

## 工会可见性（2026-09-07）

- 表：`live_guild_visibilities`（`guild_id` + `cms_user_id`，唯一索引）
- 创建工会：自动写入当前登录 CMS 用户一条可见记录
- 列表 `guildList` / 下架列表：非管理员只看可见表；管理员/超管看全部
- CMS 页：运营 → 工会 → **工会可见性**（侧栏靠**角色授权**显示，不写死管理员）
  - 选 CMS 用户 → `el-transfer` 双栏：左=未授权上架工会，右=已授权；箭头移动即批量授权/撤销
  - 接口：`guildVisibilityByUserList`、`batchGrantGuildVisibility`、`batchRevokeGuildVisibility`、`guildListForVisibility`（拉全量上架，不过滤可见性表）
  - 使用场景上通常只把该页授给管理员，但机制与其它 CMS 页一致
- **社交日志同规则**（非管理员仅可见工会下主播数据；管理员看全部）：
  - 直播记录 / 收益流水 / 每日流水 / 本周流水 / 视频通话日志（含对应导出）
  - **工会转账**（`cmsGuildIncomeSettlementLogList` / 批量审核 / 工会结算导出）
  - 关联：`live_rooms.guild_id`（通话按 `receiver_id`=主播间）
  - 辅助包：`module/cmsvis`（避免与 liveroom/liverecord 循环依赖）
  - **未限制**：短视频观看记录（按观众维度，无自然工会字段）
- 历史工会无记录时普通用户看不到（可用本页授权，或手工插表）

## 工会类型与分佣（2026-09-08）

- `live_guilds`：`guild_type`(0普通/1币商)、单一字段 `share_percent`（分佣比例%）、`creator_id`/`creator_name`（创建时写入当前 CMS 用户，编辑不改）
- 普通工会强制写全局「工会分佣」；币商工会可自定义；默认取流水分佣配置的工会分佣，未配置则 **10%**
- **工会周结算**：币商工会用自身 `share_percent`，**结算时仅 `total_gift_income`（礼物流水）× 比例 → 可收 USD**；视频通话等其它社交流水照常累计入账，不参与币商工会结算扣减；普通工会仍用阶梯/分项规则
- **主播周结算**：币商工会名下主播流水分佣按 **0%**，开播底薪也按 **0**（币商工会无开播底薪）；其余主播用全局主播分佣 + 薪资档
- **工会转账信息**（2026-09-12）：`live_guild_transfer_infos` 对齐 HaiPay 代付——选 **CountryCode**（`country.HaiPayPayoutCountryCodes`）自动推导 **Currency**（如 ID→IDR）；另存 accountType/phone/email/payeeName/accountNo/bankCode；CMS 工会列表「转账信息」下拉国家
- **HaiPay 代付发薪**（2026-09-12）：CMS HaiPay 配 `payoutEnabled` + `payoutAppIds`(如`IDR:25280`) + `payoutUsdRates`(如`IDR:16000`)；工会转账页审核通过后「批量转账」调 `/{currency}/pay/apply`；回调 `/webhook/haipay/payout/notify`（status=2→转账成功，3→回审核通过可重试）；金额=`settlementReceivableUsd × 汇率`

## 币商 H5 部署（2026-09-09）

- CMS：`/config/coin-merchant-deploy`（仿 H5 直播部署：密钥保存 + zip 上传解压）
- 静态前缀 `/coin-merchant`；测试域 `coin-merchant.bigtktool.shop` → `/home/ec2-user/cdn/coin-merchant`；正式 `coin-merchant.saralive.net`
- 表 `coin_merchant_deploy_cfgs.deploy_secret`；`coinmerchantdeploy.Init` → `SetCoinMerchantDeploySecretProvider`
- App 组中间件 `MiddlewareH5Crypto`：`X-H5-Client=1` 用 H5 密钥；`X-Coin-Merchant-Client=1` 用币商密钥；算法同 AES-256-GCM + base64；无对应 Header 则明文
- 角色需授权页 `CoinMerchantDeployManagement`

## 工会长端部署（2026-12-04）

- CMS「前端部署 → 工会长端部署」`/config/guild-leader-deploy`（域名映射 + zip 上传解压，无加解密密钥）
- `siteKey=guild-leader`，静态前缀 **`/guild-leader`**，默认目录 `/home/ec2-user/cdn/guild-leader`
- 接口 `POST /guildLeaderDeploy/getGuildLeaderDeployInfo`、`saveGuildLeaderDeployCfg`、`deployZip`；角色授权页 `GuildLeaderDeployManagement`

## 分享活动页部署（2026-11-06）

- CMS：`/config/share-activity-deploy`（仿渠道下载落地页：域名映射 + zip 上传解压）
- `siteKey=share-activity`，静态前缀 **`/share-activity`**，默认目录 `/home/ec2-user/cdn/share-activity`
- 表 `share_activity_deploy_cfgs`；角色授权页 `ShareActivityDeployManagement`

## 幸运礼物奖池配置与开奖（2026-11-09）

- 表 `lucky_gift_pool_cfgs`（单行）：`pool_balance`（默认 **1000 万**）、`contribute_percent`（进池比例%）、`win_probability`（中奖概率%）、`total_consume_amount` / `total_payout_amount`（幸运礼物累计消费/返奖，开奖时 syndb 累加；退池扣减返奖累计；CMS 只读）
- 全局 5 挡倍率权重：`lucky_gift_multiplier_tiers.gift_id=0`（与单礼物挡位同表）
- 临时入账表 `lucky_gift_pool_pending_balances`：`amount` + `status`(0未处理/2处理中/1已处理)；冷启结算窗口与 PrepareRestart 排空时**不直加** `pool_balance`
- CMS：`/live/gift/lucky-gift-pool-cfg`（`LuckyGiftPoolCfgManagement`）；API `/luckyGiftPoolCfg/get|save`
- **入库**：奖池行与倍率挡位均走 **syndb SetXxx / New**；CMS 保存后 `FlushUntilIdle` 再刷内存；开奖扣/加池只 `SetPoolBalance` 入队（不每次强刷盘）
- **开奖串行队列** `luckygiftpoolcfg`：送礼 `count` 次各自抽完再合并；单次流程=按比例进池 → 中奖概率 → 仅「类型合法且返奖≤奖池」挡位参与权重随机 → 玩家中奖扣池；钱包加钻失败则 `EnqueueRefundPayout` 退回扣池
- **冷启**：`event.ColdStart`（非热重启子进程 HTTP 就绪时发；热重启子进程仅 `HotStart`）。启动至延时合并完成前强制不中奖，进池写 pending；`ColdStart`/`HotStart` 后 **10s** 延时定时器入队合并 pending→`pool_balance`（Claim 防双加，队列串行）
- **PrepareRestart**：停收 + 排空队列按不中奖处理，进池写 pending
- 开奖参数以全局奖池配置为准（不再用单礼物 RTP/挡位做池内判奖）

## 主播收到礼物ID（2026-11-06）

- 表 `anchor_received_gifts`（复合主键 `anchorId_giftId`，去重 + `count` 累计件数）；订阅 `RevenueEventEvent`（仅普通/幸运礼物，按流水 `count` 累加）
- 内存 ListCache 按主播缓存行列表，最多 **2000** 种礼物；满后不再记新礼物ID，已有的继续累加数量；App 只读缓存
- App：`POST /gift/receivedGiftIds`（Sofie：`/sofie/present/browseReceivedIds`），入参 `anchorId`，出参 `list[{giftId,count}]`

## 主播相册（2026-11-06）

- 表 `anchor_photos`（snowflake id + soft delete，syndb）；ListCache 按主播缓存
- 上限：`live_cfgs.max_anchor_photos`（CMS 直播配置，默认 **100**，仅服务端校验；暂不下发 App `/cfg`）
- App：`POST /anchorPhoto/list`、`/upload`（可多 `file`）、`/delete`（`photoIds` 批量）
- Sofie：`/sofie/gallery/browsePhotos`、`uploadPhoto`、`removePhoto`

## 主播相册视频上限（2026-11-09）

- `live_cfgs.max_anchor_videos`（CMS「直播配置」同页，默认 **100**，0/空按默认）；`anchorvideodao.SetMaxVideosProvider(livecfg.GetMaxAnchorVideos)`
- 仅服务端上传校验；dao 兜底默认亦改为 100（原 50）

## 主播相册视频大小上限（2026-11-12）

- `live_cfgs.max_anchor_video_file_size_mb`（CMS「直播配置」基础配置，默认 **100** MB，0/空按默认）
- App：`GET/POST /sysInfo/cfg`（Sofie `/sofie/boot/loadConfig`）下发 `maxAnchorVideoFileSizeMB`
- 上传：`/anchorVideo/upload` 流式校验用 `livecfg.GetMaxAnchorVideoFileSizeBytes()`

## 主播相册短视频价格挡位（2026-11-12）

- 表 `anchor_video_price_tiers`（首次启动 AutoMigrate）；CMS「直播管理 → 主播相册短视频价格」`AnchorVideoPriceTierManagement`
- CMS：`/anchorVideoPriceTier/*` 列表/增删改/上下架；改动后刷内存
- App：**只读内存** `POST /anchorVideo/priceTierList`（Sofie `/sofie/gallery/browseVideoPrices`），**禁止查库**
- 权限：角色勾选该页面；菜单 `/live/anchor-video-price-tier/tier-list`

## 主播相册视频上传（2026-11-12）

- **仅单个** `file`（multipart）；必填 `price`（`0`=免费，`>0` 自定义钻石价，**不校验**价格挡位）、可选 `description`（可空，最多 200 字）
- 表字段：`anchor_videos.price` / `description`；列表/上传应答带出 `id`
- 旧 App：`POST /anchorVideo/upload`；Sofie：`/sofie/gallery/uploadVideo`

## 主播相册视频列表/付费（2026-11-12）

- 列表：`POST /anchorVideo/list` **读主播列表缓存**（miss 从库加载最多 **1000**），再 `pageIndex/pageSize` 分页
- 上传新增 / **修改** / 删除：刷新该主播列表缓存（`PublishList`；删除后再 `RefreshVideoListCache` 对齐库）
- 修改：`POST /anchorVideo/update`（Sofie `/sofie/gallery/updateVideo`），入参 `videoId`/`price`/`description`；`price=0` 免费，`>0` 自定义钻石价（不校验挡位）
- 列表项：`id` / `price` / `description` / **`paid`**（`price==0` 免费默认 true；主播本人 true；否则查购买记录）
- 购买缓存：**key=`userId_anchorId`**，val=付费记录列表；`unlock` 成功后刷新
- 表 `anchor_video_purchases`；App `POST /anchorVideo/unlock`（Sofie `/sofie/gallery/unlockVideo`）

- CMS：`/config/upload-resource` **云桶开关**（S3 兼容，面向 CF R2）
- 字段：`s3Enabled` / **`s3PublicDomain`（云桶访问域名，App 拼文件 URL）** / `s3Endpoint`（R2 S3 API）/ `s3Bucket` / AK·SK / `s3KeyPrefix`（如 `test`、`prod`）；Region 固定代码内 `auto`，CMS 不展示
- **开（只写云）**：multipart **流式** `Upload` 直传云桶，**不写本地/临时文件**；App/CMS 公开 URL 走 `s3PublicDomain`；读优先云对象
- **关（只写本地）**：只落 `storagePath`，URL 用 `resourceDomain`
- AWS SDK v2 默认 CRC32 与 R2 不兼容，须 `RequestChecksumCalculation=WhenRequired`，否则 PutObject 易 **401 Unauthorized**
- 业务子路径：`images/`、`shortvideo/`、`cms/`、`export/`；库内存如 `shortvideo/uuid.mp4`（仅开云桶时的新上传）
- **CMS 导出**：开云桶时写完 → Publish 上云 → **立刻删本地导出文件**；TTL / `deleteExport` 清云对象（导出生成过程仍短暂落盘再上传，因 CSV 流式分页）
- **历史迁移**：按钮「刷本地到云桶」→ `POST /upload/syncLocalStorageToS3`（扫旧本地，跳过 `export/`）
- 开云桶时短视频上传**跳过**本地磁盘水位检查

## 数据库备份（2026-09-09）

- CMS：`/config/db-backup`（`DbBackupCfgManagement`）
- 表 `db_backup_cfgs`：`enabled` / `storage_prefix`（首次 `guid/db_backup`）/ `retain_days`（默认 1）/ 最近成功失败摘要
- 定时：订阅 `DayEvent`（每天 0 点）；关开关或未开云桶则跳过
- 流程：`mysqldump|gzip` → 临时目录 `{storagePath父}/staging/db-backup` → 上传云桶 → 按保留天数删旧对象
- 还原：选 `.sql.gz` + 填目标库名（不存在则 `CREATE DATABASE`）；仅允许当前 `storage_prefix` 下文件
- 依赖：云桶开启；主机装 `mysqldump`/`mysql`（或 mariadb 同名工具）

## 充值渠道策略（2026-09-09）

- **Google Play：必须保留，接入/重构第三方渠道时一律不动**
- **Google Play RTDN webhook**（2026-11-04）：Sara `POST /webhook/googlePlay/rtdn`；Sofie 专用 `POST /webhook/sofie/googlePlay/rtdn`（同一处理逻辑；Pub/Sub Push 按 App 分开填域名+路径）。不进 Sofie `gen_sofie` 映射
- **Google Play App 显示**（2026-12-04）：CMS「配置部署 → Google Play」开关 `app_visible`，默认关。`GET /sysInfo/cfg`（Sofie `loadConfig`，Mivya `readConfig`）从内存下发 `googlePlayVisible`，无配置或关闭为 false
- **Google Play 订单校验**（2026-12-18）：全局默认 **校验**（Google API）；App 包列表 → **Google Play 订单校验** 可按包关闭（`app_pkg_google_play_order_verify_cfgs`）。关闭后 App 上报 `purchaseToken` 直完成订单（`sv:`+token 哈希作 third_order_id）；`/sysInfo/cfg` 下发 `googlePlayOrderVerifyEnabled`
- 第三方渠道目标：**多国收单**（至少印尼、印度、菲律宾、马来西亚、南美等），非仅 IDR
- **支付 SDK / 通道会频繁替换**：业务线与通道实现必须解耦（见下「可插拔 Provider」）
- 统一业务流：建本地充值单 → Provider 出 `payUrl` → 异步 notify 验签 → `CompleteOrder` 发币
- App/CMS **对外 API、订单模型、档位/币商逻辑不跟某个 SDK 绑定**；换通道只换 Provider + 配置，不重做业务
- **已落地（2026-09-09）**：去掉 yhpay；`ChannelPayProvider` + **HaiPay 全球收银台美金包装** Provider
- **已去掉汇率**：删除 `module/fxrate`、CMS 加点/查汇率；法币表与渠道支付解耦
- HaiPay：`POST /global/cashier/collect/apply`，`currency=USD`；`region` = App `currencyCode`（区域码如 ID/PH，或 IDR 等）直接映射，空则 CMS `defaultRegion`；订单落库 **USD**；notify=`/webhook/haipay/collect/notify`
- HaiPay 验签：下单应答 / 查单应答 / 回调拼串均不注入 appId；**发币不以回调验签为准**（2026-09-14）：notify 收到后 `POST /global/cashier/collect/query`（appId+orderId+orderNo，商户私钥签名），`status=2` → `CompleteChannelPayOrder`；**非成功** → `FailChannelPayOrder`（`RechargeOrderStatusFailed=3`，CMS 显示「失败」，remark=`haipay status=N`）；超时仍用 `Cancelled=2`；回调/查单应答验签失败只打日志
- App 区域列表：`POST /fiatCurrency/fiatCurrencyListForApp` **硬编码** HaiPay region（`currencyCode`=区域码）；CMS 法币页与此无关
- HaiPay 本地代收国家配置：`App 可见`是国家/地区是否可用及是否下发给 App 的唯一开关；代收币种只决定 `/{currency}/collect/apply` 接口。AppId 或支付方式配置异常不得反向把地区判成关闭，应在创建订单时返回对应配置错误。
- HaiPay 代收支付方式按 `业务类型 + 国家/地区 + 币种` 隔离保存和缓存；每个币种只允许一条支付方式，同一国家的 USD 与本地币方式不可混用。业务类型是可扩展维度，当前 1普通用户代收、2币商代收、3普通用户代付、4工会代付，共用表结构与 DAO。
- CMS：`/config/haipay`（`HaiPayCfgManagement`）；表 `haipay_cfgs`
- 第三方支付入口可见性（2026-10-23）：全局在 `/config/third-pay-deploy`（`haipay_cfgs`）；**按包覆盖**在 App 包列表 → **第三方支付可见性**（`app_pkg_third_pay_visibility_cfgs`），未配置回落全局；`GET /sysInfo/cfg` 按请求头 `X-App-Package` 下发 `tVisable` + `tH5Visable`
- 付款人资料：表 `channel_pay_user_profiles`（主键=userId，RowCache）；**需登录** `getChannelPayUserProfile` / `saveChannelPayUserProfile`（userId 取 token）；空则 App 引导填写再下单；CMS 测试走 `*ForTest`
- 表 `yhpay_cfgs` / 列 `fiat_currency_cfgs.adjust_percent` 可残留库中；不强制 DROP
- Google Play 不动

## 邀请充值返还（2026-09-11）

- 订阅 `RechargeGoldArrivedEvent`：被邀请人已账号首充且在 `first_recharge_at + validDays` 内，每次充值给邀请人 `CreditedGold * rewardPercent%`（reason=34）
- CMS：活动管理 → 邀请充值返还（默认 5% / 30 天）；表 `invite_recharge_reward_cfgs`
- 排除：白名单、币商；人工确认也计返佣；手机号注册邀请码同步写 `user_exts.inviter_id`

## 充值事件（逐步收敛）

流水线：`completeOrder` → `UsdIncomeArrivedEvent` → **wallet** 加赠发币 → `RechargeGoldArrivedEvent`

| 事件 | 含义 | 订阅 |
|------|------|------|
| `UsdIncomeArrivedEvent` | 美金入账(待发币, Kind 区分) | wallet、报表、用户累计美金 |
| `RechargeGoldArrivedEvent` | 充值金币到账(含 IsAccountFirst/IsTierFirst) | VIP、邀请返佣、首充推送 |
| `RechargeOrderCreatedEvent` | 建单 | 订单超时等 |

- 白名单 → `total_virtual_recharge`；真实 USD → `total_recharge`；用户 `total_recharge` 含虚拟
- 币商：发币但不走 VIP/邀请返佣/账号档位首充

### 可插拔渠道 Provider（约定）

```
App/CMS 建单 API  ──►  recharge 业务（写订单、白名单）
                              │ QuotePay → 美金包装固定 USD
                              ▼
                     ChannelPayProvider（RegisterChannelPayProvider）
                     CreatePay → payUrl；notify → CompleteChannelPayOrder
                              │
                           HaiPay（当前）
```

- **稳定层**：渠道/币商建单 / CMS 测试 / `CompleteChannelPayOrder` / `PayChannel` 3·4
- **易变层**：各 SDK HTTP、签名、配置表/CMS、webhook
- **错误码**：158–160 = `ChannelPayNotConfigured` / `CreateFailed` / `CurrencyNotSupported`
- **Google Play / iOS**：永远不进 ChannelPayProvider

## live_rooms.status 未入库（2026-09-14）

- **现象**：CMS 下架成功（内存踢缓存），重启后又全上架；库里 `status` 全是 1，但 `updated_at` 会变。
- **根因**：`SetStatus` 调了 `syndb.AddData`，但 `initLiveRoom` 漏了 `RegQuick(LiveRoomStatus)`；未注册列 `AddData` 静默丢弃。
- **修复**：`entity/live/live_room.go` 补 `syndb.RegQuick(TbLiveRoom, LiveRoomStatus)`。全 entity 交叉扫过：其余 `AddData` 常量列均已 Reg（收益表靠 `regLiveRoomIncomeCols`）。
- **已下架状态**：修代码前丢的 DB 状态无法自动恢复，需 CMS 重下架或 SQL。

## CreateRoom title/cover 参数反了（2026-09-14）

- **现象**：`/liveRoom/roomList` 里 title 像文件名（`xxx.jpg`），cover 像被拼成 CDN+原标题（如 `https://.../Hi`）。
- **根因**：`room_app_mgr.CreateRoom` 调 `NewLiveRoom(anchorId, guildId, title, cover, notice)` 时把 `coverName` 和 `req.Title` 传反了；仅影响**新建**房间（已有房间走 update 分支不受影响）。
- **修复**：改为 `NewLiveRoom(..., req.Title, coverName, req.Notice)`。已写反的数据需手工/脚本对调或主播重设。

## 设备码注册风控 CMS（2026-09-14）

- 菜单：**系统配置 → 安全合规 → 设备码注册风控**
- 配置落在 `account_cfgs`：开关 / 最大注册数(默认3) / 每天最多注销次(默认1)
- 与「账号配置」共用 `/accountCfg/getAccountCfg|saveAccountCfg`，两页保存时都会回传对方字段，避免互相覆盖
- 无配置行时内存默认：风控**开启** + 3 + 1（与原先硬编码一致）

## Sofie App 新前缀（2026-10-05）

- 旧 App URL 继续可用；新路径 `POST /sofie/{模块}/{动作}`，模块名和动作名全部另起，请求体字段不变
- 代码：`go-src/api/sofie/`（`routes_gen.go` 由 `gen_sofie.py` 生成），`main` 在 `controller.Init()` 之前调 `sofie.Init()`
- **新增/改名 App 接口必须改 `gen_sofie.py` 再跑生成**，同步 `routes_gen.go` / `openapi_map_gen.go` / `README.md`；约定见 `.cursor/rules/sofie-app-api.mdc`
- 对接表：`go-src/api/sofie/README.md`
- Apifox/OpenAPI 只在 `config/local` 导出：旧 App `openapiPath`，Sofie / Mivya / Roveya 各用 `sofieOpenapiPath`、`mivyaOpenapiPath`、`roveyaOpenapiPath`（及对应 `*SwaggerPath`）；Roveya 导入说明 `go-src/api/roveya/APIFOX.md`，批量导出 `pub-tool/go-local/export-app-openapi.bat` → `go-build/roveya-openapi.json`。测试/审核/正式不要加这些项
- `RegAPIHandler` 裸路由（如 `/liveRoom/create`）GoFrame 不会自动生成 OpenAPI；导出时在 `core/httpserver/openapi_raw_routes.go` 的 `MergeOpenApiRawHandlerRoutes` 补全（App 过滤导出与 Sofie remap 前均会 merge）

## 1v1 房间独立表（2026-10-05）

- 不再使用 `live_room_cfgs.category=4`；1v1 成员在 `one_to_one_rooms`（主键=主播ID，含上下架）
- 大厅/Hot 列表可同时展示该主播直播间；App 1v1 列表只看 `one_to_one_rooms` 上架
- 开通：App `POST /liveRoom/createOneToOne`、CMS `/oneToOneRoom/create`；CMS 页 **主播与工会管理 → 1v1房间**
- 1v1 通话分钟价在 `one_to_one_rooms.billing`，不读 `live_room_cfgs.billing`

## 语聊房麦位（开发中，未发版）

- 麦位状态只认 `voice_chat_mic_seats.status`（1~4）；创建/开播/上麦等路径必须显式 `SetStatus`
- **勿写**旧字段迁移、`Effective*`/`Normalize*` 读时兜底、兼容未发布版本的额外分支
- App 麦位 UI：读 `voiceChatMicState`/cmd41 每席 `status`（1空闲 2锁麦 3在麦 4在麦禁音），说明见 DTO `VoiceChatMicSeatItem.status` 的 dc
- 语聊 WS：cmd41 麦位广播、42 禁音单播、43 申请结果单播、**44 抱下麦单播**（`kickVoiceChatMic` 成功推送给被抱下观众）

## CMS「埋点」一级菜单（2026-10-10）

- **一级目录「埋点」**：每个业务事件单独一页；页内 **总数 + 日/周/月折线图（次数）**。
- 示例事件：发起视频通话次数。路由/权限/后端统计约定见 **`cms-tracking-events.md`**。

## HaiPay AppId 测试/正式（2026-10-05）

- 枚举：`go-src/constants/country/haipay_app_id.go`；测试 25238 起全币种，正式目前仅 USD `7810` / MYR `7730` / IDR `7724` / 收银台 `7545`
- CMS **系统配置 → HaiPay** 开关 `useProdAppID`（`haipay_cfgs`，**默认开启正式**）；关闭=测试，开启=正式；代收/代付/查单按此选择

## CMS 用户列表异步导出（2026-11-10）

- `ExportTypeUserList` / `UserList:export` → `/cmsExport/submitJob`；复用当前筛选（key/时间/白名单/主播）
- Go：`module/cmsexport/user_list.go` 分页调 `userinfo.QueryUserInfo`；CMS：`user-list.vue` + `utils/user-list-csv.ts`
- 发版后非超管角色需在权限里勾选「导出」

## Banner 跳转链接拼接 token（2026-11-10）

- App `appBannerList` / Sofie `browseHome`：**所有**上架 Banner 的 `link` 只追加 `token`（`xrtoken.GetAppToken(userId)` 已有票）；不拼 `shareCode`/`shareTx`；已去掉 CMS「分享类型」

## CMS 模拟器黑名单日志（2026-11-10）

- 事件 `SimulatorLoginDeniedEvent`：设备码快捷登录 / App 邮箱登录因模拟器拦截时 `event.Pub`，`simulatorblacklistlog` 订阅后 syndb 写入 `simulator_blacklist_logs`
- 字段：IP、设备码、注册时间(已有账号 CreatedAt)、登录方式、邮箱、账号ID、CPU/设备信息、拦截时间
- CMS：用户管理 → `SimulatorBlacklistLogListManagement` `/user/simulator-blacklist-log`；列表 API `/simulatorBlacklistLog/listSimulatorBlacklistLog`
- 发版后需给角色勾选该菜单权限；冷启/热启后 AutoMigrate 建表

## 1v1 视频通话流水（2026-12-02）

- 扣钻石仍按分钟；货币流水和主播收益流水先留在内存，通话结束合并成各一条再 `syndb` 入库
- 订阅 `PrepareRestart`，热重启刷盘每轮也会把内存流水刷进入库队列，避免关机丢掉未结束通话的记录
- 结束时未满 30 秒的最后一分钟仍退钻；流水还在内存里就从合并金额里扣掉，已经入库的只减这一分钟

## Google Play 安装标记（2026-12-03）

- `user_exts.google_play_installed` 已废弃，不再写入。列保留，历史值不回写、不清理
- `user_exts.app_whitelist` 默认否，置真后不再改回。`installReferrer` 以 `tjuserid=` 开头时自动标记；用户列表「标记为App白名单」也可手动标记。白名单用户不触发 Google Play 风控

## App 包风险检查开关（2026-12-03）

- `app_pkgs.risk_check_enabled`，CMS App 包列表可启用/关闭；默认关闭。列表列名是风控状态。开关从关到开会先弹确认，取消则保持关闭
- 启动和 CMS 保存后整表进 `apppkg` 内存（`GetAppPkgFromMemoryByPackageName`），不要再查库
- 2026-12-08 解封国家已下线：CMS 页 `/config/app-pkg-risk-countries`、接口 `getAppPkgRiskCountries` / `saveAppPkgRiskCountries` 已删除。`app_pkgs.risk_country_codes` 列未 DROP
- `POST /liveRoom/oneToOneRoomList`（Sofie `browseDirectBooths`）按请求头 `X-App-Package` 读内存：风控关则不限。风控开时，App 白名单只返回高级主播，其余用户只返回普通主播。关注列表同样过滤
- `POST /liveRoom/oneToOneRoomList` / `followedOneToOneRoomList`：排序按 `anchor_work_status`（工作在前）；`statusFilter`：0 全部 / 1 工作 / 2 离线；列表项 JSON 字段名仍为 `onlineStatus`，取值 0 离线 / 1 工作（对齐 `anchor_work_status`）
- `POST /liveRoom/followedOneToOneRoomList`（Sofie `browseFollowedDirectBooths`）只返回当前用户已关注、且 1v1 在架的主播；过滤、风控与 1v1 列表相同
- CMS `POST /guild/cmsMyGuildAnchorVideoCallRevenueLogList`：当前登录用户担任会长的工会，名下**全部**主播未结算收入（视频通话等可为0；含 `totalSocialIncome`）。以 `live_rooms` 为准，金额读 `live_room_income_unsettleds`（周结算清零），缓存有则回填。独立 ListRes DTO，OpenAPI/Apifox 可导入
- CMS `POST /guild/cmsMyGuildAnchorVideoCallTotalList`：当前登录用户担任会长的工会列表，每项只回 `guildName`、`totalSocialIncome`（未结算社交流水，读 `guild_income_unsettleds`，缓存优先）。有独立 Res DTO，OpenAPI/Apifox 可导入
- CMS `POST /guild/cmsMyGuildAnchorDailyEffectiveLiveLogList`：工会长端（与 `cmsMyGuildAnchorVideoCallRevenueLogList` 同权限别名）传 `roomId`（主播用户 ID）+ `page`/`pageSize`，查该主播每日流水；逻辑与 App `appAnchorDailyEffectiveLiveList` 共用（含前 2 页缓存）。须为当前用户会长名下主播
- 每日流水「在线时间累计」`total_ws_online_duration`：每 10s 遍历内存上架 1v1 `GetAllOneToOneRooms`；工作中且 WS 在线 +10 秒（排除统计黑名单用户类型）；工作中且连续 5 分钟 WS 离线则自动 `anchor_work_status` 置离线
- 工会长 H5 四个接口（`getMyGuildProfile`、上述三个 `cmsMyGuild*`）在 `openapiExportAll:false` 时仍打进主 `openapiPath`（`openapi_app.go` 白名单），Apifox 按默认 App 文档重新导入即可，不必开全量 CMS 导出
- 2026-12-07 正式服 `system_total_stats.total_gold/total_diamond` 已按当时 `SUM(user_infos.gold/diamond)` 写成 313533.3 / 159346。展示仍走原事件累加列，重启后进程从这行加载。旧进程在重启前若再刷 syndb，可能把内存旧值写回。
- `POST /userInfo/getUserExt`（Sofie `fetchExtra`）的 `riskTriggered` 只读当前登录用户 `user_exts.app_whitelist`：白名单为 false，不是白名单为 true。不入库，与被查询 userId 无关
- 主播工作状态：`one_to_one_rooms.anchor_work_status`（0 离线 / 1 工作，默认 0；仅 `POST /userInfo/reportAnchorWorkStatus` 修改，须有 1v1 配置行）；**不下发** `getUserExt`（Sofie `submitAnchorWorkStatus`）

## 分人群搭讪话术（2026-12-02 已下线）

- CMS 页 `/operation/customer-service/user-segment-greet-script-cfg` 与 Go 包 `usersegmentgreetscript`、CMS 接口 `/userSegmentGreetScript/*` 已删除，不再开发
- 表 `user_segment_greet_scripts` 未 DROP；观众上线主播招呼 `AudienceOnlineAnchorGreetManagement` 仍保留

