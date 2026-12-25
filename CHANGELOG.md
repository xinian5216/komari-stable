# Changelog

本文件记录 Komari Stable 的每个版本。格式约定：

- **Fixed**：修复了什么（含 issue 引用）。
- **Security**：安全修复（含 CVE/GHSA 编号）。
- **Compatibility**：对数据库 / Agent / Docker / API / 配置的影响（无影响也要写明）。
- **Upgrade**：升级方法。
- **Rollback**：回滚方法。

版本规则：`<上游版本>-stable.<序号>`，序号从 0 递增；上游版本基线为 `1.5.0`（基于 tag `1.5.0-fix1`）。

---

## 1.5.0-stable.16 — 已发布（2026-12-25）

### Fixed & Changed

- **修复 WebSocket v2 上报误刷 POST 在线态定时器问题**（`#56`）：
  - `handleV2RPC` 在处理 `agent.report` 时改为按真实传输方式传递 `markPresence`（仅 HTTP POST 传 `true`，WebSocket 传 `false`），与 `ingestReport` 既有契约保持一致；`agent.pull` 同步按 `allowWait` 保护 `refreshPostPresence`。
  - `WebSocketV2RPC` 在节点重新建立 WebSocket 会话时调用 `clearPostPresence(uuid)` 立即清理残留的 35s POST fallback 在线定时器，消除动态 IP 断线重连场景下的面板离线滞后及 `notifier` `connectionID` 覆盖竞态。
  - 补充 `web/api/client/report_v2_presence_test.go` 单测覆盖 WS 与 HTTP POST 在线态区分及定时器清理。
- **修复 HTTP GeoIP 单元测试的空指针 panic 与外网限流波动**（`#56`）：
  - `utils/geoip/geoip_test.go` 中 `testIpAddr` 遇到错误或空记录改为 `t.Fatalf` 提前终止，避免空指针解引用。
  - `TestIpApi`、`TestGeojs` 与 `TestIpInfo` 改为通过本地 `httptest.Server` 桩响应，避免 CI 因外部免费 GeoIP 接口超时或限流而偶发失败。

### Compatibility

- 无数据库 Schema、Agent v2 线协议、既有 API 或 Docker 部署方式变更；既有实例不会被自动覆盖，仅发布不可变 Docker 标签 `v1.5.0-stable.16`。

### Upgrade & Rollback

- 升级前备份 data 目录；裸机校验 `SHA256SUMS` 后替换二进制，Docker 改为 `ghcr.io/xinian5216/komari-stable:v1.5.0-stable.16` 重建容器。回滚仅需换回 `v1.5.0-stable.15` 二进制或不可变 Docker 标签。

## 1.5.0-stable.15 — 已发布（2026-12-11）

### Fixed & Changed

- **内嵌默认前端更新到 `komari-web-stable@v1.5.0-stable.9`**（`a1d78fc31fd406f35bab0a66aae34aa315e8b688`，不可变 tag）：
  负载通知表格新增行内一键“默认开启”开关及添加/编辑弹窗复选框；离线通知页面新增“新加入服务器默认开启”与“新节点默认宽限期（秒）”全局配置卡片，并修复无既有关联行节点的单行编辑兜底；同步补全 5 份语言包（`komari-web-stable#44`）。
- **随包首选主题及主题市场目录同步到 `komari-next-stable@v1.4.19-stable.10`**（`f3c93c15cb56cfeba9266d1caefc5a4530d5dc51`，不可变 tag，SHA-256 `daa186c2633dea90c21892f440f974e547f573f4c14095555e12d4a3d25012ff`）：
  同步更新 `bundled-themes.lock.json` 与 `theme-market/v1.json`。`v1.4.19-stable.10` 优化了首页延迟弹窗与图表过渡动画，消除 Tailwind v4 与 `tw-animate-css` 的位移冲突及背景深灰闪烁，增加按压预取、同步缓存与等高骨架屏过渡。
- **GeoIP 稳定性修复**（`#50`）：
  - 新节点首次或瞬态 GeoIP 查询失败时记录 `Warn` 日志并做短退避重试（最多 2 次），避免因单次 `ipinfo.io` 5 秒超时导致新探针需等待 5 分钟才补齐国家。
  - v2 RPC（HTTP POST 与 WebSocket）统一向 `ingestBasicInfo` 传入 `c.ClientIP()` 作为 `fallbackIP`。
  - `MaxMindGeoIPService.UpdateDatabase()` 修复异常路径互斥锁泄漏，改用 30 秒超时下载至同目录临时文件、通过 `maxminddb.Open` 校验有效性后再原子替换并重载。
- **负载通知与离线通知新增「新加入服务器默认开启」**（`#51`）：
  - `LoadNotification` 新增 `default_on` 字段（默认 `false`），`EditLoadNotification` 改为显式 `map` 更新零值，新建节点时自动关联所有 `default_on=true` 规则并重载调度器。
  - 新增 `offline_notification_default_on`（默认 `false`）与 `offline_notification_default_grace_period`（默认 `180` 秒）配置，开启后新建节点自动启用离线通知。

### Security

- **Go 工具链与 `golang.org/x/net` 安全更新**（`#52`）：
  Go 工具链由 `1.26.11` 升至 `1.26.12`，`golang.org/x/net` 由 `v0.60.0` 升至 `v0.64.0`（同步更新 `x/crypto@v0.60.0`、`x/sys@v0.50.0`、`x/text@v0.44.0`、`x/sync@v0.25.0`），关闭 5 项标准库及 2 项 `x/net`（`GO-2026-7051`、`GO-2026-7052`）可达漏洞（`govulncheck` 0 可达漏洞）。

### Compatibility

- `load_notifications` 仅通过 GORM `AutoMigrate` 增量新增 `default_on` 列（默认 `false`），不删除或修改已有列；`configs` 键值表按需新增两项默认关闭的配置键。存量节点与现有规则不受影响。
- 无 Agent v2 协议、既有 API 破坏性变更或 Docker 部署方式变更；既有实例不会被自动覆盖，仅发布不可变 Docker 标签 `v1.5.0-stable.15`。

### Upgrade & Rollback

- 升级前备份 data 目录；裸机校验 `SHA256SUMS` 后替换二进制，Docker 改为 `ghcr.io/xinian5216/komari-stable:v1.5.0-stable.15` 重建容器。回滚仅需换回 `v1.5.0-stable.14` 二进制或不可变 Docker 标签（旧版二进制仍可兼容读取含增量列的 SQLite 主库，必要时亦可恢复升级前自动归档备份）。

## 1.5.0-stable.14 — 已发布（2026-12-10）

### Fixed & Changed

- **内嵌默认前端更新到 `komari-web-stable@v1.5.0-stable.8`**（`3649f44fd9b9b0132534d200e000953d944c8787`，不可变 tag）：
  包含 `-stable.N` 市场更新版本比较修复（`komari-web-stable#39`）及生产/构建依赖安全更新（`cross-spawn`、`react-router`、`i18next`、`vite`、`terser` 等，生产依赖审计 0 漏洞）。
- **随包首选主题更新到 `komari-next-stable@v1.4.19-stable.9`**（`93e5f6c49278cab55fdc234389736876e98c07c6`，不可变 tag，SHA-256 `f4ae088e404e5da4aca87a7047c306442d712e01e8208f57215e6787053c64aa`）：
  将首页节点卡片延迟图表弹窗升级为居中 `Dialog` + 固定联动多列数据/图例面板，解决多线路被 Tooltip 遮挡与裁切问题；同步升级 `next` 至 `16.5.1`、`i18next`、`cross-spawn` 等安全依赖（`npm audit` 0 漏洞）。
- **同步可选主题市场目录（`theme-market/v1.json`）与插件市场目录（`plugin-market/v1.json`）**：
  - `next` 更新至 `1.4.19-stable.9`，`Lumina` 更新至 `1.1.6-stable.2`（`4941dbb694d76388189463c6303b84b6c07c5a005394f10d040aff334e1e2e5c`，含非破坏性依赖安全修复）。
  - 包含 `v1.5.0-stable.13` 之后已合入的 `cf-ddns@v0.1.6-stable.1` 与 `komari-passkey@v0.1.17-stable.1` 插件市场更新。

### Compatibility

- 无 Server API、数据库 Schema、Agent v2 协议、配置格式或 Docker 部署方式变更。
- `/admin`、`/manage`、`/install`、`/database-recovery` 继续避开 Workbox navigation fallback；`/terminal` 继续返回 `410 Gone`。
- 既有实例不会被自动覆盖；运行中的面板需要管理员显式升级。仅发布不可变 Docker 版本标签 `v1.5.0-stable.14`。

### Upgrade & Rollback

- 升级前备份 data 目录；裸机校验 `SHA256SUMS` 后替换二进制，Docker 改为 `ghcr.io/xinian5216/komari-stable:v1.5.0-stable.14` 重建容器。回滚仅需换回 `v1.5.0-stable.13` 二进制或不可变 Docker 标签。

## Unreleased

### Fixed

- **修复后台服务器列表详情抽屉崩溃（React Slot 异常）**：内嵌默认前端更新到 `komari-web-stable@v1.5.0-stable.7`
  （`8db73b9be94feb655a112c529a2179ba2e6943eb`，不可变 tag）。此前内嵌版本 `v1.5.0-stable.6`
  （`4c613a2c33311f0833d99bb935bf6456c36fc816`）中，`src/components/ui/drawer.tsx` 的 `DrawerContent`
  在 `DrawerPortal` 直接子节点带有显式 JSX 空格 `{" "}`（源自上游提交 `05365b4`）；fork 将
  `@radix-ui/react-dialog` 维护到 `^1.3.1` 后，Radix `DialogPortal` 把每个子节点包一层
  `PortalPrimitive asChild`，纯文本空格进入 Radix Slot 即抛
  `Primitive.div failed to slot onto its children. Expected a single React element child or \`Slottable\`.`，
  导致登录后台点击任意服务器名称后整个 `/admin` 页面落入 ErrorBoundary、详情抽屉完全无法打开。
  新版本仅删除该处及 `</DrawerPrimitive.Content>` 尾部共两处空格节点（最小 diff，2 行），不改组件结构、
  不降级 React / Radix / Vaul、不改任何接口与视觉行为；抽屉方向（桌面右侧 / 移动端底部）、焦点管理、
  Escape 关闭、遮罩、主题与响应式行为均保持。回归：Web 仓库 Playwright 冒烟套件扩充至 12 用例
  （新增 5 个后台抽屉用例：两个节点详情、桌面/移动端方向、深色主题、遮罩与滚动锁定、完成按钮与
  Escape 关闭、零未捕获异常），修复前 5/5 失败、修复后通过；`v1.5.0-stable.7` 发布提交上
  `required-gate`、`security-gate`、`secret-gate`、`browser smoke (production build)` 四项必需门禁全部成功。
  Server 构建仍按锁定 commit 执行 `npm ci` 与 `npm run build`；`/admin`、`/manage`、`/install`、
  `/database-recovery` 继续避开 Workbox navigation fallback，`/terminal` 继续返回 `410 Gone`。
  随包首选主题 `komari-next-stable@v1.4.19-stable.5` **保持不变**。既有实例不会被自动覆盖。

### Security

- **2026-11 Go 与核心依赖安全修复（GO-2026-6859 / GO-2026-6865 / GO-2026-6278）**：
  - Go 最低构建版本及全部 CI / 发布工具链从 `1.26.10` 更新为 `1.26.11`，修复 `net/http` 在 HTTP/1
    `MaxBytesReader` 超限时的 header 竞态崩溃（`GO-2026-6859` / `CVE-2026-97054`）。
  - `github.com/klauspost/compress` 从 `v1.17.11` 升至 `v1.20.2`，修复两块帧 panic（`GO-2026-6865` /
    `CVE-2026-116591`，涉及指标 t-digest zstd 编解码）。
  - `github.com/gorilla/websocket` 从 `v1.5.3` 升至 `v1.5.4-0.20240701034025-d67f41855da4`，使用
    `crypto/rand` 生成 WebSocket mask key（`GO-2026-6278`）。
  - Compatibility：无 Server API、数据库 Schema、Agent v2 协议、配置格式或 Docker 部署方式变更；
    随包主题与内嵌前端资产不变。
- 继承 `v1.5.0-stable.7` 前端的安全维护状态（相对 `v1.5.0-stable.6` 无新增依赖变更，Web 侧生产依赖审计 0 漏洞）。

### Changed

- **新增可选的稳定主题目录**：`theme-market/`（`v1.json`、校验脚本与独立 workflow）作为可选安装源发布
  （已收录 `komari-next-stable@v1.4.19-stable.8` 与 `komari-theme-lumina-stable@v1.1.6-stable.1`），
  不改变 Server 运行时行为，不自动安装或替换任何站点主题。

### Compatibility

- 无 Server API、数据库 Schema、Agent v2 协议、配置格式或 Docker 部署方式变更。
- 内嵌默认前端由 `v1.5.0-stable.6`（`4c613a2c…`）升级为 `v1.5.0-stable.7`（`8db73b9…`），仅含上述
  抽屉崩溃修复与回归测试；随包首选主题 `komari-next-stable@v1.4.19-stable.5` 的 commit 与 sha256 不变。
- `/admin`、`/manage`、`/install`、`/database-recovery` 继续避开 Workbox navigation fallback；
  `/terminal` 继续返回 `410 Gone`。
- 既有实例不会被自动覆盖；运行中的面板需要管理员显式升级。已移除的远程命令 / 终端 / Agent 文件管理
  能力继续保持不可访问（路由 `410 Gone`、RPC 注销与事件拒绝不受影响）。
- 仅发布不可变 Docker 版本标签，不创建、不移动 `stable` / `latest` 浮动标签。

### Upgrade

- 升级前备份 data 目录；裸机通过现有安装器选择更新，或校验 `SHA256SUMS` 后替换对应平台二进制；
  Docker 改为新的不可变版本标签重建容器，保留 data 卷与配置。升级后首次加载新前端即可获得抽屉修复。

### Rollback

- 停服后换回上一版本二进制或不可变 Docker 标签，保留原有数据与配置；本次没有新增数据库迁移，
  回滚不涉及数据恢复。

## 1.5.0-stable.11 — 已发布（2026-10-28）

**基线**：同 `1.5.0-stable.10`（上游 `1.5.0-fix1` / `0ca87aa`），在 `.10` 之上增量（PR #38、#39）。

### Changed

- **内嵌默认前端更新到 `v1.5.0-stable.6`**：`bundled-themes.lock.json` 的 `embedded_default_frontend`
  从 `komari-web-stable@v1.5.0-stable.4`（`ad7ad0557805d445e638efa4acecd964eb0df1b8`）更新为
  `v1.5.0-stable.6`（`4c613a2c33311f0833d99bb935bf6456c36fc816`，不可变 tag；含 `v1.5.0-stable.5`
  的全部内容）。安全修复：zod 升至 4.6.7（GHSA-mrhx-c7xc-m3w5 / CVE-2023-54404，数组校验内存耗尽），
  `/admin/pprof` 的 `profiles` 数组增加 `.max(16)` 长度上限；fast-uri 3.1.9、serialize-javascript 7.1.4。
  构建修复：`@types/node` 显式声明为 devDependency，重新生成 lockfile 不再丢失 Node 类型。依赖更新：
  react/react-dom 19.3.1、@radix-ui/themes 3.3.0、tailwindcss 4.3.3 等 22 项 minor/patch。新增
  Playwright 浏览器冒烟套件（7 用例，生产构建 + mock 后端）并作为第四个必需门禁。Server 构建仍按锁定
  commit 执行 `npm ci` 与 `npm run build`；`/admin`、`/manage`、`/install`、`/database-recovery` 继续避开
  Workbox navigation fallback，`/terminal` 继续返回 `410 Gone`。随包首选主题
  `komari-next-stable@v1.4.19-stable.5` **保持不变**。既有实例不会被自动覆盖。
- **CI 资产准备的 Node 工具链从 23 固定为 22 LTS**：`.github/actions/prepare-assets/action.yml` 的
  `actions/setup-node` 与 `bundled-themes.lock.json` 的 `embedded_default_frontend.build.node_version`
  同步从 `23` 改为 `22`。原因：Node 23 在 Setup Node.js 下载阶段出现二十余分钟停滞，拖慢甚至阻塞
  prepare-assets 及后续全部 job；内嵌前端 `komari-web-stable@v1.5.0-stable.6` 的官方 CI 与浏览器
  冒烟均使用 Node 22 完成并通过，兼容性有现成依据。Go 工具链、Web 源码锁定版本、随包主题与全部
  业务代码不变。

### Compatibility

- 无 Server API、数据库 Schema、Agent v2 协议、配置格式或 Docker 部署方式变更。
- 随包首选主题 `komari-next-stable@v1.4.19-stable.5` 保持不变（commit 与 sha256 不变）。
- `/admin`、`/manage`、`/install`、`/database-recovery` 继续避开 Workbox navigation fallback；
  `/terminal` 继续返回 `410 Gone`。
- 既有实例不会被自动覆盖；运行中的面板需要管理员显式升级。
- 仅发布不可变 Docker 版本标签 `v1.5.0-stable.11`，不创建、不移动 `stable` / `latest` 浮动标签。

### Upgrade

- 升级前备份 data 目录；裸机通过现有安装器选择更新，或校验 SHA256SUMS 后替换对应平台二进制；
  Docker 改为 `ghcr.io/xinian5216/komari-stable:v1.5.0-stable.11` 重建容器，保留 data 卷与配置。

### Rollback

- 停服后换回 `v1.5.0-stable.10` 二进制或不可变 Docker 标签，保留原有数据与配置；本次没有新增数据库迁移。

## 1.5.0-stable.10 — 已发布（2026-10-23）

**基线**：同 `1.5.0-stable.9`，在 `.9` 之上增量（PR #32、#33、#36）。

### Security

- **Go 证书信任安全修复（GO-2026-6809 / CVE-2026-111943）**：最低构建版本和全部 CI / 发布工具链从
  `1.26.9` 更新为 `1.26.10`，使 `crypto/x509.Certificate.Verify` 拒绝已不可信的中间证书。修复前
  `govulncheck` 可从 TLS 邮件通知路径复现该告警；使用修复工具链后重新扫描验证。仅更新 Go 补丁版本，
  `go.sum` 与第三方依赖版本不变。Compatibility：数据库、Agent v2、API、配置格式和 Docker 部署方式不变；
  证书链包含被拒绝中间证书的连接将失败，这是本次安全修复的预期行为。Upgrade：全部门禁通过后发布新的
  不可变 stable tag，管理员需替换二进制或手动更新固定版本镜像；仅更新源码或系统 Go 不会修复已发布
  二进制。Rollback：恢复旧二进制 / 固定版本镜像并保留数据目录；旧版本仍存在此证书信任风险。

### Changed

- **新增可选的稳定插件目录**：`plugin-market/`（`v1.json`、校验脚本与独立 workflow）作为可选安装源
  发布（PR #32、#33），不改变 Server 运行时行为，不自动安装任何插件。

### Compatibility

- 无业务源码、数据库结构、Agent v2 协议、HTTP API 或配置格式变更（PR #36 仅更新 Go 补丁版本）。
- 仅发布不可变 Docker 版本标签 `v1.5.0-stable.10`，不移动 `stable`/`latest`。

### Upgrade / Rollback

- 升级前备份数据，管理员显式替换二进制或更新固定版本镜像；回滚换回 `v1.5.0-stable.9` 并保留数据，
  旧版本仍存在本次证书信任风险。

## 1.5.0-stable.9 — 安全更新（已发布，2026-10-10）

**基线**：同 `1.5.0-stable.8`，在 `.8` 之上增量（PR #29、#30）。

### Security

- **2026-10 Go 安全维护**：构建工具链固定为 `1.26.9`，修复 GO-2026-6603/6604/6605/6607/6608/6609/
  6610/6611/6612/6613/6617 涉及的标准库漏洞；`golang.org/x/net` 升至 `v0.60.0`，连带采用它要求的
  x/crypto `v0.57.0`、x/sys `v0.48.0`、x/text `v0.42.0`、x/sync `v0.23.0`。x/text 同时修复
  GO-2026-6629。仅更新这一模块族，未升级框架、ORM 或其它依赖。Compatibility：最低构建版本为
  Go 1.26.9；数据库、Agent v2、API、配置和 Docker 部署方式不变。Upgrade：合入并完成全部门禁后另行
  发布新不可变 stable tag。Rollback：未部署前撤回本补丁即可；发布后可换回旧二进制/镜像并保留数据，
  但旧版本仍含上述漏洞。

### Fixed

- 修复旧工具链与依赖导致的 `govulncheck` 失败；发布构建与安全检查统一使用 Go 1.26.9。

### Compatibility

- 无业务源码、数据库结构、Agent v2 协议、HTTP API 或配置格式变更。
- 核心前端与随包主题继续使用原有锁定版本（`komari-web-stable@v1.5.0-stable.4`、
  `komari-next-stable@v1.4.19-stable.5`）。
- 仅发布不可变 Docker 版本标签 `v1.5.0-stable.9`，不移动 `stable`/`latest`。

### Upgrade / Rollback

- 二进制：通过现有安装器选择更新，或校验 SHA256SUMS 后替换二进制，保留 data 目录；
  Docker：使用 `ghcr.io/xinian5216/komari-stable:v1.5.0-stable.9` 重建容器。
- 回滚换回 `v1.5.0-stable.8` 二进制或不可变 Docker 标签；本次安全修复没有新增数据库迁移。

## 1.5.0-stable.8 — 已发布（2026-09-21）

**基线**：同 `1.5.0-stable.7`，在 `.7` 之上增量（PR #27、#28）。

### Security

- **升级 `golang.org/x/crypto` 至 `v0.52.0`（模块级加固）**：关闭 Dependabot 当前开放的全部 13 条
  x/crypto/ssh 公告（CVE-2026-39827~39835、42508、46595~46598，first_patched_version 均为
  v0.52.0）。本仓库仅导入 blake2b/blake2s/chacha20poly1305/ripemd160/scrypt/sha3 子包
  （`pkg/jsruntime/crypto`），未导入受影响的 ssh 子包，漏洞代码路径不可达，属供应链与纵深加固。
  v0.52.0 的模块依赖（x/net v0.54.0 / x/sys v0.45.0 / x/term v0.43.0 / x/text v0.37.0）均不高于
  当前选择版本，无连带升级。GO-2026-5932（openpgp 子包，上游标注无修复版本）未导入、继续跟踪。
  Compatibility：无数据库 / Agent / Docker / API / 配置影响，无用户可见行为变化。
- **新增 `/api/login` 登录限流（为后续 Argon2id 迁移提供入口保护）**：未鉴权登录端点现以两个
  独立维度限流——来源维度（TCP 直连对端，burst 10、持续 30 次/分钟）与账号维度（sha256(原始
  用户名) 键控，连续失败 5 次后进入 5s→10s→20s→40s→60s 封顶的短时退避冷却；无永久锁定；
  15 分钟无失败自动恢复）。触发限流返回 `429 Too Many Requests`（可计算时附 `Retry-After`），
  响应不区分触发维度、不泄露用户名是否存在。**账号失败计数仅在完整登录成功（密码 + 2FA +
  会话）后清零**：密码正确但 2FA 缺失/错误同样累计失败，防止持有密码者以错误 2FA 空转未来的
  内存强化 KDF。来源维度**不使用 `c.ClientIP()`**（gin 未配置可信代理，转发头可伪造），
  改用不可伪造的 `RemoteAddr` 直连对端；代价是同一反向代理/NAT 后的用户共享来源桶
  （`SECURITY.md` 运维建议已说明，残余风险见 `TECH_DEBT.md` 条目 5/6）。两个 limiter 均为
  内存有界（10000/20000 条目上限 + TTL 清理 + 容量压力下淘汰过期/最旧条目）、并发安全、
  零新增依赖。行为变化：过量登录请求可能收到 `429`；认证成功条件、错误密码（`401`）、
  2FA 交互流程与密码禁用（`403`）语义均不变。Compatibility：无数据库 / Agent / Docker /
  API 字段影响，无密码格式变化。

### Compatibility

- 无数据库 schema 变化；无 Agent 协议（v2）变化；无 HTTP API 字段变化。
- 无密码哈希格式变化：`passwd` 仍按既有格式存储，本版本不含 Argon2id、不含任何密码迁移或
  自动升级逻辑（Argon2id 迁移为后续独立工作）。
- 登录限流为进程内内存状态，重启即清空，回滚不会遗留账号锁定。
- 仅发布不可变 Docker 版本标签 `v1.5.0-stable.8`，不移动 `stable`/`latest`。

### Upgrade / Rollback

- Docker：`docker pull ghcr.io/xinian5216/komari-stable:v1.5.0-stable.8` 后重建容器；或运行文档化
  一键安装命令选择更新。运行中的面板不会被自动升级。
- 回滚按既有 stable 流程（还原上一版本二进制/镜像 + `data/backup/` 备份）执行；本版本未改变
  passwd 存储格式与数据库结构，回滚风险低。

## 1.5.0-stable.7 — 已发布（2026-09-21）

**基线**：同 `1.5.0-stable.6`，在 `.6` 之上增量（PR #26）。

### Fixed

- **修复一键安装管道模式立即退出**：`curl ... | sudo bash` 从 stdin 执行时不再被误判为
  sourced 脚本，也不会把脚本正文占用的 stdin 当成交互输入。存在控制终端时，语言选择与后续菜单
  统一从 `/dev/tty` 读取；下载到文件执行、无终端参数模式和测试 source 行为保持兼容。

### Compatibility

- 无数据库 Schema、迁移、Agent v2 协议、HTTP API、配置格式、Release 资产命名或 Docker 部署方式变更。
- 文档中的 `curl ... | sudo bash` 一键命令已由合入提交修正；既有实例不会被自动修改。

### Upgrade / Rollback

- 重新运行文档化的一键安装命令即可；交互语言/菜单选择现在保持与终端连接。Server 升级仍为手动、仅提醒。
- 如需要，使用上一版本 `v1.5.0-stable.6` 二进制或不可变 Docker 标签回滚。

## 1.5.0-stable.6 — 已发布（2026-09-21）

**基线**：同 `1.5.0-stable.5`，在 `.5` 之上增量（PR #25）。

### Changed

- **内嵌默认前端重新 pin 到 `v1.5.0-stable.4`**：`bundled-themes.lock.json` 的
  `embedded_default_frontend` 从 `komari-web-stable@v1.5.0-stable.3`
  （`8364f47105fd91a0ba529eea020278077dfae50d`）更新为 `v1.5.0-stable.4`
  （`ad7ad0557805d445e638efa4acecd964eb0df1b8`，不可变 tag），修复同基础版本 stable 修订比较：
  后台现在会把 `1.5.0-stable.3 -> stable.5/stable.6` 识别为新版本并显示红色更新图标；检查只提醒，
  不自动升级。Server 构建按锁定 commit 执行 `npm ci` 与 `npm run build`。
- **随包首选主题重新 pin 到 `v1.4.19-stable.5`**：`bundled_preferred_theme` 从
  `komari-next-stable@v1.4.19-stable.1`（`96a4bd966f164ff681d15da2f6e2d4ab682539ff`）更新为
  `v1.4.19-stable.5`（`9b579fe4e4801d1388e3c7db5189710de50b3c86`，不可变 tag）。锁定的
  `dist-release.zip` SHA256 为
  `3abf9f4246be148686517874edbc874dc6482114391c5db5d8f77914164bde68`，包内 manifest
  版本为 `1.4.19-stable.5`，因此全新安装的主题管理页能显示准确 stable 修订号。既有实例不会被
  自动覆盖，需管理员在主题管理中点击"更新主题"。

### Compatibility

- 不修改数据库 Schema、Agent v2 已有字段、HTTP API、配置格式或 Docker 部署方式。
- 使用不可变 Docker tag 的部署不受影响；仍引用历史 `:stable` 的容器将停留在最后一次已发布摘要，
  不会再被新 Release 自动推动升级。

### Upgrade / Rollback

- 手动升级到本版本一次即可（旧构建的比较代码不可靠，可能无法显示本次更新）；主题更新需在主题
  管理中手动点击。
- 回滚：恢复上一版本 Server 二进制/Release；主题可通过导入旧主题包回退。

## 1.5.0-stable.5 — 已发布（2026-09-20）

**基线**：同 `1.5.0-stable.4`，在 `.4` 之上增量（PR #23、#24）。

### Changed

- **Server 更新改为仅提醒、必须人工触发（Issue #22）**：GitHub 正式 Release 仍供管理后台检测并显示
  新版本与 Release Notes，但发布工作流不再创建或移动 Docker `stable` / `latest` 浮动标签，只推送
  与 Release 同名的不可变 `v1.5.0-stable.N` 标签。历史 `:stable` 保持冻结，不删除、不重写。
- **供应链加固**：全部第三方 GitHub Action 固定到完整 commit SHA 并附精确版本注释；新增必需的 CI
  策略检查，拒绝移动 Action 引用、废弃 workflow 与 `curl | shell/tar` 安装器；固定版本的
  Gitleaks 与 Zig 归档下载后先做 SHA-256 校验再解压。

### Compatibility

- 无数据库或 Agent 协议变更；既有监控数据、Agent、主题与安装路径保持兼容。
- 正式 Release 仍供管理后台检测并显示新版本与 Release Notes，但发布工作流不再创建或移动
  Docker `stable` / `latest` 浮动标签；历史 `:stable` 保持冻结。

### Upgrade / Rollback

- 升级 Server 必须由管理员显式执行：裸机重新运行升级脚本；Docker 先把镜像 tag 改为目标
  `v1.5.0-stable.N`，再手动 pull/recreate。后台红色更新图标只提示，不执行升级。
- 回滚方式不变（换回旧二进制/旧镜像 tag，复用同一 data 卷）。

## 1.5.0-stable.4 — 已发布（2026-09-19）

**基线**：同 `1.5.0-stable.3`，在 `.3` 之上增量（PR #20、#21）。

### Security

- **移除高风险远程控制面（Issue #2）**：服务端不再提供远程命令、Web 终端、任务下发和 Agent
  远程文件管理。相关实现与 `admin:exec`、任务、终端、远程文件 RPC 已删除；旧 HTTP 路径统一返回
  `410 Gone`，未知旧 RPC 返回 `Method not found`。服务端过滤 Agent 上报的 `exec` / `terminal` /
  `file` capability，并在事件下发层再次拒绝这些方法；CI 新增静态守卫，防止后续误恢复。

### Changed

- **内嵌默认前端重新 pin 到 `v1.5.0-stable.3`**：`bundled-themes.lock.json` 的
  `embedded_default_frontend` 从 `komari-web-stable@v1.5.0-stable.2`
  （`6a697a1656af4a92b8ae5dd2a0262a1b8cf4ca6d`）更新为彻底删除远程命令、终端、Agent 文件管理 UI 与
  专用依赖的 `v1.5.0-stable.3`（`8364f47105fd91a0ba529eea020278077dfae50d`，不可变 tag）。
  随包首选主题 `komari-next-stable@v1.4.19-stable.1` **保持不变**。

### Compatibility

- 不修改数据库、Agent/API、配置格式或 Docker 部署方式。任务与结果表保留，便于回滚；
  启动时仅把 `exit_code IS NULL` 的遗留任务结果标记为取消，已完成历史不变。
- 旧 Agent 仍可连接、上报监控、执行 ping 和接收普通消息。旧 `agent.taskResult` /
  `agent.file.result` 报文会得到成功确认后被忽略；服务端不会向任何版本 Agent 下发远控事件。
- 旧远控 HTTP API 有意改为 `410 Gone`，旧远控 RPC 有意改为 `Method not found`。这是安全移除，
  不提供兼容开关。
- 监控、告警、Ping/网络测试、备份、数据库兼容与升级保持可用。

### Upgrade / Rollback

- 升级方式不变（`install-komari.sh --migrate --yes`，或 Docker 换 tag）；升级过程中未完成的遗留
  命令任务会被取消而不是执行。
- 回退到 `1.5.0-stable.3` 的二进制/镜像即可；数据库无 schema 变化，无需回滚数据。

## 1.5.0-stable.3 — 已发布（2026-09-18）

**基线**：同 `1.5.0-stable.2`，在 `.2` 之上增量。

### Fixed

- **theme=next 时后台被 Service Worker 显示成公开首页**：fresh install 仍默认 `theme=next`，`/` 仍由
  Komari Next 提供。`/admin`、`/manage` 等核心路径强制使用嵌入式 default frontend，
  并从 HTML 中去掉根作用域 SW 注册。`/sw.js` 与 `/registerSW.js` 不被公开主题覆盖；升级后的
  `/sw.js` 在 Workbox 脚本前追加 core-route network bypass（不改写生成代码），旧 fallback
  不再把 Next 首页当成 `/admin` 返回。浏览器 E2E 见 `e2e/`。
- **原地迁移改为可验证的离线事务**：目标二进制先在旧服务运行期间下载并强制校验本仓库发布的
  `.sha256` / `SHA256SUMS`；通过磁盘空间门禁后才停止服务，离线打包并验证 `data/`，不再在线复制
  SQLite/WAL。历史二进制备份不再在迁移前删除。
- **启动成功判定升级**：不再仅等待三秒检查 systemd；现在轮询 systemd、`/ping` 和
  `/api/version`，并核对目标版本。超时或版本不符时，同时恢复旧二进制与离线数据归档，失败版本的
  data 会另存供取证。
- **迁移文档与门禁校准**：Agent 最低安全建议统一为 1.5.0；AI Agent 索引修正真实 `configs`
  表名并补齐 capability 三态、远控门禁和迁移风险。Web、Agent、Komari Next 三个配套仓库新增
  各自的 `AGENTS.md`。

### Changed

- **内嵌默认前端重新 pin 到 `v1.5.0-stable.2`**：`bundled-themes.lock.json` 的
  `embedded_default_frontend` 从 `komari-web-stable@v1.5.0-stable.1`
  （`b69e706a147887c96290068e9f1bad9ebe37fe55`）更新为修复 PWA fallback 的 `v1.5.0-stable.2`
  （`6a697a1656af4a92b8ae5dd2a0262a1b8cf4ca6d`，不可变 tag）：Workbox denylist 覆盖
  `/admin`、`/terminal`、`/manage`、`/install`、`/database-recovery`。随包首选主题
  `komari-next-stable@v1.4.19-stable.1` **保持不变**。

### Compatibility

- 不修改数据库 Schema、Agent v2 已有字段、HTTP API、配置格式或 Docker 部署方式。
- `/` 与 `/instance/*` 仍由当前公开主题提供；`/admin`、`/manage` 等核心路径强制使用嵌入式
  default frontend；`/sw.js` 与 `/registerSW.js` 不被公开主题覆盖。
- 外置 MySQL/PostgreSQL 指标库仍需用户按数据库自身方式备份；Server 脚本只负责本机 `/opt/komari`。

### Upgrade / Rollback

- 替换二进制或更新镜像即可，无需数据库操作；已安装旧 SW 的浏览器在更新 `/sw.js` 后恢复后台访问。
- 回退到 `1.5.0-stable.2` 的二进制/镜像；数据库无 schema 变化。

## 1.5.0-stable.2 — 已发布（2026-09-17）

**基线**：同 `1.5.0-stable.0`（上游 `1.5.0-fix1` / `0ca87aa`），在 `1.5.0-stable.1` 之上增量。

### Security

- **远控能力按 Agent 自报的 capability 门禁**：Server 现在保存 Agent 上报的 capability 与
  `privilege_level`（内存态，无数据库变更），并在下发 `agent.exec` / `agent.terminal.request` /
  `agent.file` 前核对：Agent 明确声明不含该能力 → **拒绝下发**并返回明确的 `capability unavailable`
  错误（exec 还会在任务里记录被跳过的节点），不再依赖"用户点了以后 Agent 再拒绝"。
  未上报 capability 的旧 Agent 维持历史行为（不因为"没有声明"而被禁止）。
- **发布不可变策略随版本冻结**：`stable-release.yml` 的二进制、校验和与 Docker 作业全部
  使用**被发布 tag 自己**的 `scripts/release-guard.sh`；`workflow_dispatch` 的补缺重跑同样 checkout
  该 tag（此前 checksums 作业会回退到触发分支的脚本）。历史 tag 不含 guard 时 **FAIL CLOSED**
  （`this legacy release does not contain the immutable release guard; automatic repair is refused`），
  未来 `stable` 分支的改动无法再改变过去 Release 的不可变规则。

### Changed

- **内嵌默认前端重新 pin**：`bundled-themes.lock.json` 的 `embedded_default_frontend`
  从 `komari-web-stable@v1.5.0-stable.0`（`c9d4749`）更新为
  `komari-web-stable@v1.5.0-stable.1`（`b69e706a147887c96290068e9f1bad9ebe37fe55`，不可变 tag）。
  该前端按 Agent capability 隐藏/禁用终端、文件管理器与工作台入口，并显示"该 Agent 未启用远程控制"；
  对未上报 capability 的旧节点保持原 UI；安装命令生成器改为 `--enable-remote-control` 显式 opt-in。
  随包首选主题 `komari-next-stable@v1.4.19-stable.1` **保持不变**。

### Compatibility

- Agent v2 协议不变：只新增可选字段（`agent.report` 的 `capabilities` / `privilege_level`），
  旧 Agent 不发送时不改变任何行为；数据库 schema 不变；API 与配置格式不变；Docker 部署方式不变。
- 已发布的 `v1.5.0-stable.0` / `v1.5.0-stable.1` tag 与资产均未改动。

### Upgrade

- 常规升级：替换二进制或更新镜像即可，无需数据库迁移。首次启动后会逐步从 Agent 的上报中获知
  capability；在获知之前按旧行为处理。

### Rollback

- 回退到 `1.5.0-stable.1` 的二进制/镜像即可；数据库无 schema 变化，无需回滚数据。

## 1.5.0-stable.1 — 已发布（2026-09-17）

**基线**：同 `1.5.0-stable.0`（上游 `1.5.0-fix1` / `0ca87aa`）。

### Fixed

- **全新安装失败时的 bundled theme 回滚边界**：安装向导的设置在写入失败时，原先只回滚刚创建的账户，
  已 seed 的 `data/theme/next` 会残留；重试时 seed 因目录已存在而跳过，使本应默认 Next 的新实例退回 `default`。
  现在 `themebundle.Seed` 的结果显式区分 `Created` / `Skipped`（并带 `Short` / `Version` / `Path`），
  写入失败时按该结果回滚**本次**创建的目录：先删账户、再清本次 seed 的主题，回到可重新安装的干净状态；
  **安装开始前就已存在的 `data/theme/next` 绝不删除或修改**（回滚会重新校验路径形状与目录内 manifest），
  单个目录不可信时放弃回滚并记录错误，绝不误删。可用且已存在的 next 目录只被"采用"（写 `theme=next`），内容保持原样。
- **多资产 Release 的主题更新选择错误**：`web/api/admin/theme.go` 的 `getGitHubReleaseDownloadURL()`
  原先直接取 `assets[0]`，当 Release 同时包含主题包与校验和（如本 fork 的 `dist-release.zip` +
  `SHA256SUMS` + `dist-release.zip.sha256`）时可能下载到校验和文件。现在**精确优先 `dist-release.zip`**、
  与资产顺序无关；多资产且无该文件时明确报错；仅"单资产旧主题"保留兼容 fallback，
  且校验和/签名/元数据类资产永不作为主题包；最终仍由既有主题 ZIP 校验器把关。

### Compatibility

- **数据库**：无 Schema / 迁移改动。
- **Agent / API**：无变化（v2 协议、HTTP API 与配置格式均未改动）。
- **Docker 部署方式**：无变化。
- **新安装默认前台**：全新安装的首选前台主题为随包内嵌的 **Komari Next**（`short = next`）；
  `/admin`、`/terminal`、recovery/restricted 页面与 fallback 仍使用嵌入式核心前端
  （`xinian5216/komari-web-stable`）。**既有实例不受影响**：升级不 seed 主题、不创建
  `data/theme/next`、不改 `theme` 配置、不动任何既有主题目录；用户手动删除该主题后也不会被自动恢复。

### Upgrade

- 原地升级方式不变（`install-komari.sh --migrate --yes`，或 Docker 换 tag）。升级过程不触碰主题配置。

### Rollback

- 回滚方式不变（换回旧二进制/旧镜像 tag，复用同一 data 卷）。`theme` 配置与主题目录不受升级影响，
  因此回滚也不需要恢复主题数据。若在新装实例上不再需要 Komari Next，后台切回 `default` 即可
  （或删除 `data/theme/next`，不会被自动恢复）。

## 1.5.0-stable.0 — 首个稳定基线（已发布，2026-09-16）

**基线**：上游 `komari-monitor/komari` tag `1.5.0-fix1`，commit `0ca87aafd184ed75f9030ede0902772142af5eec`
（上游于 2026-09-15 归档）。

相对上游基线的实质改动只有三类：两个 `pkg/jsruntime` 缺陷修复、两个可达依赖漏洞的最小升级、
以及维护文档与 CI。数据库、Agent 协议、API、配置格式与 Docker 部署方式均未改动。

### Fixed

- **`pkg/jsruntime/fs`：编码字符串被当成文件权限位**（`fs.writeFileSync(file, data, "utf8")`）。
  Node 允许在 options 位置传编码字符串，而 fs shim 会把它按八进制解析成 mode；解析失败时又退化为
  数值 0，导致文件在 Unix 上以 `0000` 创建（随后的读取直接 `EACCES`，这正是 Linux 上
  `TestNodeCoreModulesAndECMAScriptBuiltins` 与 `TestStorageDirIsConfinedAdditionalRoot` 失败的原因），
  在 Windows 上则被创建为只读文件。现在无法解析的字符串会退回默认权限。
  影响面：调用 `fs.writeFileSync` / `fs.appendFileSync` / `fs.openSync` 且传编码字符串的插件。
- **`pkg/jsruntime/child_process`：回收子进程时丢失 stdout/stderr**。
  `exec.Cmd.Wait` 会在进程退出时关闭 `StdoutPipe`/`StderrPipe`，Go 文档明确要求必须在读取完成后再调用；
  原实现与 stdout/stderr 泵并发调用 `Wait`，导致子进程已写出的输出被丢弃、流可能永远不触发 EOF。
  在 Linux 上的表现是 `TestChildProcessPermissionAndExecution` 约 8% 概率读到空输出、
  `TestChildProcessStdioAreStreams` 偶发挂起直到 8 秒超时。现在回收协程先等两个泵结束再 `Wait`，
  这也与 Node 的 `close` 语义一致（stdio 关闭后才触发）。
- 新增两个回归测试：`TestNodeFileCreationModeFromEncodingArgument`、
  `TestChildProcessOutputSurvivesProcessExit`。

### Security

- `GO-2026-5970` `golang.org/x/text` 升级 `v0.33.0 → v0.39.0`（该漏洞在本代码库中可达）。
  连带的必要传递升级：`golang.org/x/sync v0.19.0 → v0.21.0`。
- `GO-2026-5026` `golang.org/x/net` 升级 `v0.41.0 → v0.55.0`（可达）。
  连带的必要传递升级：`golang.org/x/crypto v0.39.0 → v0.51.0`、`golang.org/x/sys v0.33.0 → v0.45.0`；
  同时补齐 `go.sum` 中这两个模块在 Windows 构建与 `pkg/jsruntime/crypto` 用到的包所缺少的校验和。
- 升级后 `govulncheck ./...`：**可达漏洞 0 个**、导入包级漏洞 0 个
  （仍有 19 个仅在依赖模块中、本代码不可达的漏洞）。
- 未做依赖大扫除：除上述 5 个 `golang.org/x/*` 模块外，没有任何第三方模块版本变化。

### Compatibility

- 数据库：无变化（不修改 Schema、不新增迁移）。
- Agent：无变化（v2 协议保持冻结；服务端继续兼容官方 Agent）。
- Docker：无变化（沿用上游 `Dockerfile`、端口与数据卷约定）。
- API / 配置文件格式：无变化。
- Go 依赖：`golang.org/x/*` 五个模块升级，均为主版本内兼容升级；对外行为无变化。

### Upgrade

- 从上游 `1.5.0` / `1.5.0-fix1` 升级：直接替换二进制或镜像，无需数据迁移。
- 服务端会在检测到版本变化时自动把 `data/` 备份为 `data/backup/upgrade-<时间戳>.zip`。
- 升级后建议确认：面板可登录、节点数据正常、插件（如使用 JS 插件且传编码字符串写文件）行为正常。

### Rollback

- 换回上游 `1.5.0-fix1` 二进制/镜像即可；本次改动不含数据库迁移，无需回滚数据。
- 如已由新版本触发自动备份，可用 `data/backup/upgrade-*.zip` 恢复 `data/` 目录。
