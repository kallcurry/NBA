<p align="center">
  <img src="./frontend/public/icon.png" alt="" width="64" height="64">
</p>

<h1 align="center">Courtside · 场边</h1>

<p align="center">给 NBA 球迷的桌面记分牌。按北京时间查赛程，同屏追两场，赛后看分差。</p>

<p align="center">
  <a href="https://github.com/kallcurry/NBA/releases/download/v2.0.0-beta.10/Courtside-windows-amd64.zip"><strong>下载 Windows 版 · ZIP</strong></a>　｜　
  <a href="https://github.com/kallcurry/NBA/releases/download/v2.0.0-beta.10/Courtside-linux-amd64.deb"><strong>下载 Linux 版 · DEB</strong></a>
</p>

<p align="center">
  <a href="https://github.com/kallcurry/NBA/releases/tag/v2.0.0-beta.10">2.0 Beta 10 发布说明</a> ·
  <a href="https://github.com/kallcurry/NBA/releases/download/v2.0.0-beta.10/SHA256SUMS">校验文件</a> ·
  <a href="https://github.com/kallcurry/NBA/issues">反馈问题</a>
</p>

## 安装

| 系统 | 安装方式 |
| --- | --- |
| Windows 10 / 11 x64 | 解压 ZIP，双击 `Courtside.exe`。需要 Edge WebView2 Runtime。当前测试版尚未签名。 |
| Ubuntu 24.04 amd64 及兼容的 Debian 系发行版 | 在下载目录运行 `sudo apt install ./Courtside-linux-amd64.deb`，从应用菜单启动「场边 Courtside」。 |

也可以在 [GitHub Releases](https://github.com/kallcurry/NBA/releases) 的 **Assets** 下按系统选择文件。**Source code** 是源码，安装应用无需下载。

## 比赛日

- **选场**　正在进行的比赛优先，同组按开赛时间排列。悬停比赛卡预览双方球员，点击进入详情。点击日期打开月历，翻月、切换年份或输入日期。左右箭头逐日切换，「今天」回到当日。未公布的赛程无法提前查询。
- **追主队**　在「球队」点击星标关注主队，回到首页选「我的球队」。预约后，可提前 5、15 或 30 分钟收到应用内提醒，需保持应用运行。
- **球队与季后赛**　点队名查看赛季表现、当前阵容与近期比赛。选择位置筛选球员，点卡片查看资料和收藏。季后赛晋级图从两侧连到总决赛，悬停查看晋级路线，附加赛可单独切换。
- **双场追踪**　按 <kbd>D</kbd> 并排查看两场比赛的比分和节次，点击任一侧的箭头独立切场，或先选「换左场」「换右场」再点队标。中间的双向箭头可互换两场。
- **近 10 场**　悬停胜负标记查看日期、对手与比分，点击进入对应比赛。按 Esc 返回原来的球队位置。
- **场边资讯**　浏览 NBA 最新消息、集锦、高光与十佳球。单场详情也能查看官方发布的本场视频。文章在应用内阅读，已读内容和资讯列表保存在本机，离线可回看最近七天的缓存。腾讯体育的集锦与球员高光、直播吧收录的腾讯十佳球和 NBA 官方视频都在场边的无边框窗口播放。点「NBA 中国」可浏览官方视频中心。移动鼠标显示右上角控件，拖动点阵移窗。播放受平台广告、网络、地区、账号和系统解码支持限制。
- **十佳球相关球员**　将 NBA 视频标签与比赛日实际出场名单核对。点击球员查看当场个人统计。仅显示能对应到出场记录的球员，排列顺序不代表十佳球名次。
- **本场球员**　比赛开始后，进入详情可切换两队，查看出场时间、得分与其他技术统计。点击球员展开投篮、三分和罚球。未登场和未激活球员分开标明。
- **赛后复盘**　进入比赛即可查看比分走势。悬停查看得分回合，切换全场、当前节和末两分钟，点击分节得分、球队对比或球员数据可在同一页快速定位。打算晚点看回放时，可提前在「我的」开启防剧透，隐藏比分。点击「显示比分」即可关闭防剧透。

[球队排名](https://github.com/kallcurry/NBA/blob/main/docs/standings.png) · [季后赛](https://github.com/kallcurry/NBA/blob/main/docs/playoffs.png) · [首页预览](https://github.com/kallcurry/NBA/blob/main/docs/desktop.png) · [双场追踪预览](https://github.com/kallcurry/NBA/blob/main/docs/dual.png) · [比分走势](https://github.com/kallcurry/NBA/blob/main/docs/recap.png)

[场边资讯](./docs/media.png) · [十佳球球员](./docs/top-plays.png) · [比赛日历](./docs/calendar.png) · [球队阵容](./docs/roster.png) · [球队对比](./docs/comparison.png) · [球员技术统计](./docs/players.png)

## 快捷键

鼠标移到窗口底部可唤出导航。双击顶部空白处可最大化或还原窗口。

| 按键 | 操作 |
| --- | --- |
| <kbd>←</kbd> / <kbd>→</kbd> | 在首页切换上一场、下一场 |
| <kbd>D</kbd> | 当天至少有两场比赛时，打开双场追踪 |
| <kbd>1</kbd> · <kbd>2</kbd> · <kbd>3</kbd> · <kbd>4</kbd> | 依次打开首页、球队、数据榜、我的 |
| <kbd>5</kbd> | 打开场边资讯 |
| <kbd>Esc</kbd> | 关闭弹窗或从详情页返回 |

## 关于比分和数据

- **视频直播**　场边不内置直播流。在「观赛渠道」选择 NBA 官方或腾讯体育后，会在浏览器打开对应平台。
- **赛季数据**　取自 [NBA 球队资料](https://www.nba.com/teams)，本地缓存 30 分钟。季后赛从球队赛程汇总系列赛胜场，排名推演不代表官方确认。
- **动效**　在「我的」开启「减少动效」可关闭入场动画与动态背景。
- **开场与动效**　打开应用时同步加载赛程，点击或按键可跳过开场。「我的」中可关闭动效。资讯页每两分钟检查更新。
- **比分更新**　优先使用 [NBA 比赛页](https://www.nba.com/games)，超时或返回无效数据时自动尝试 [腾讯体育](https://sports.qq.com/) 和 [虎扑](https://nba.hupu.com/games)。将鼠标悬停在同步状态或比赛详情的日期上可查看来源。各平台的时间精度、前场篮板、出场状态及逐回合数据可能不同，缺少的统计不会按零计算。比赛中约每 2.5 秒查询一次，空闲时约每 10 秒检查，比赛详情页约每 5 秒检查球员统计。比赛时钟的「≈」表示依据连续走表的短时估算，切回窗口或重新联网会立即查询。数据源可能有延迟，看到「离线缓存」时，显示的是上次成功获取的比分。
- **图文和榜单**　得分走势来自 NBA 比赛详情，按比分变化计算交替领先、战平、最大领先和最长连续得分。逐回合未同步或与比分不符时只展示分节数据。数据榜可按得分、篮板、助攻、抢断和盖帽排序，范围限于所选比赛日各队的代表球员。
- **本机保存**　关注的球队、收藏的球员、预约和偏好都留在当前设备。Beta 2 及更早版本升级后，可能需要重新设置关注和预约。

<details>
<summary><strong>从源码构建</strong></summary>

在 Linux amd64 上准备 Go 1.26+、Node.js 24、npm、GCC、make、zip、dpkg-dev、GTK 3 和 WebKitGTK 4.1 开发包（Ubuntu 安装 libgtk-3-dev、libwebkit2gtk-4.1-dev）。Go 与 Wails 管理窗口及数据接口，SQLite 缓存赛程。前端采用 Vue 3、TypeScript、Pinia 和 Vue Router，Vite 构建页面，ECharts 绘制分差走势。

```sh
git clone https://github.com/kallcurry/NBA.git
cd NBA
make test package
```

`dist/` 中包含 Windows ZIP、Linux DEB 和 `SHA256SUMS`。Windows 使用 WebView2，Linux 使用 GTK 3 和 WebKitGTK。桌面版通过 Wails 调用 Go。仅在诊断模式下用 `courtside -serve` 启动 `127.0.0.1:45327`。

桌面端通过本机 WebSocket 接收今日赛况，连接中断时自动轮询。默认使用内存和 SQLite。多实例共享短期赛程缓存时可选配环境变量 `COURTSIDE_REDIS_URL`，请使用可信的 Redis 服务。

</details>

---

场边是非官方球迷项目。项目代码采用 [MIT 许可](./LICENSE)。[第三方组件及字体](./licenses)、球队标识、球员肖像和比赛数据的权利归各自权利人所有。
