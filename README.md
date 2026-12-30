<p align="center">
  <img src="./web/icon.png" alt="" width="92" height="92">
</p>

<h1 align="center">Courtside · 场边</h1>

<p align="center">
  <strong>给 NBA 球迷的桌面记分牌</strong><br>
  按北京时间查赛程，同时追两场比赛，赛后看懂分差在哪一节被改写。
</p>

<p align="center">
  <a href="#下载安装"><img src="https://img.shields.io/badge/Windows_10%2F11-x64-23649c?style=flat-square" alt="Windows 10 和 11 x64"></a>
  <a href="#下载安装"><img src="https://img.shields.io/badge/Linux-amd64_DEB-23649c?style=flat-square" alt="Linux amd64 DEB"></a>
  <a href="https://github.com/kallcurry/NBA/actions/workflows/desktop.yml?query=branch%3Amain"><img src="https://github.com/kallcurry/NBA/actions/workflows/desktop.yml/badge.svg?branch=main" alt="桌面版构建状态"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-364961?style=flat-square" alt="MIT"></a>
</p>

<p align="center">
  <a href="https://github.com/kallcurry/NBA/actions/workflows/desktop.yml?query=branch%3Amain"><strong>获取桌面版 Beta 2</strong></a>　·　
  <a href="#比赛日">功能预览</a>　·　
  <a href="#快捷键">快捷键</a>　·　
  <a href="https://github.com/kallcurry/NBA/issues">反馈问题</a>
</p>

![场边首页，鼠标悬停在火箭与湖人的比赛卡片上，封面显示双方球员和比分](./docs/desktop.png)

## 比赛日

**今天看哪场？** 鼠标掠过下方的比赛卡，封面跟着换到这场对决。点一下进入详情。拖大窗口，封面、队标和比分一起放大，一排也能放下更多场次。点击日期可以查看今天前后三天的赛程。

**两场都打到最后一节？** 按 <kbd>D</kbd> 并排看两场比分和节次，点下方的队标组合更换比赛。想知道一场球是怎么打完的，打开「图文 / 数据」，逐节看比分、单节得分和分差走势。

<p align="center">
  <a href="./docs/dual.png"><img src="./docs/dual.png" width="38%" alt="双场追踪，并排查看比赛和球队近况"></a>
  &nbsp;
  <a href="./docs/recap.png"><img src="./docs/recap.png" width="58%" alt="公牛半场领先 6 分，第三节被老鹰反超，最终惜败 1 分"></a>
</p>

**只想跟自己的主队？** 在「球队」搜队名或缩写，关注后回首页选「我的球队」。预约比赛后，可在「我的」选择提前 5、15 或 30 分钟提醒。提醒在应用内显示，记得保持应用运行。

**准备下班看回放？** 提前打开「我的 → 防剧透」，隐藏比分。想看比赛视频时，从「观赛渠道」选择 NBA 官方或腾讯体育，用浏览器打开。场边不内置视频直播。

## 下载安装

登录 GitHub 后，打开 [桌面版构建页](https://github.com/kallcurry/NBA/actions/workflows/desktop.yml?query=branch%3Amain)，选择最新一次带绿色对勾的构建。在 **Artifacts** 区域下载 **Courtside-desktop**，解压后按系统选择文件。

| 系统 | 安装方式 |
| --- | --- |
| Windows 10 / 11 x64 | 解压 `Courtside-windows-amd64.zip`，运行 `Courtside.exe`。需要 Edge WebView2 Runtime，测试版尚未签名。 |
| Ubuntu 24.04 amd64 及兼容的 Debian 系发行版 | 在解压目录运行 `sudo apt install ./Courtside-linux-amd64.deb`，从应用菜单启动「场边 Courtside」。 |

构建文件有保留期限。如果已过期，可以按下方「从源码构建」的说明自行打包。

## 快捷键

鼠标移到窗口底部可唤出导航。双击顶部空白处可最大化或还原窗口。

| 按键 | 操作 |
| --- | --- |
| <kbd>←</kbd> / <kbd>→</kbd> | 在首页切换上一场、下一场 |
| <kbd>D</kbd> | 当天至少有两场比赛时，打开双场追踪 |
| <kbd>1</kbd> · <kbd>2</kbd> · <kbd>3</kbd> · <kbd>4</kbd> | 依次打开首页、球队、数据榜、我的 |
| <kbd>Esc</kbd> | 关闭弹窗或从详情页返回 |

## 关于比分和数据

- **比分更新**　赛程来自 [NBA 比赛页](https://www.nba.com/games)。每轮请求完成 10 秒后再同步，切回窗口或重新联网会立即查询。数据源可能有延迟，看到「离线缓存」时，显示的是上次成功获取的比分。
- **图文和榜单**　逐节回顾按各节得分生成，暂不提供逐回合记录。数据榜可按得分、篮板、助攻、抢断和盖帽排序，范围限于所选比赛日各队的代表球员。
- **本机保存**　关注的球队、收藏的球员、预约和偏好都留在当前设备。

<details>
<summary><strong>从源码构建</strong></summary>

在 Linux amd64 上准备 Go 1.24+、GCC、make、zip、dpkg-dev、GTK 3 和 WebKitGTK 4.1。Go 管理原生窗口、请求与缓存，系统 WebView 加载内嵌的 HTML、CSS 和 JavaScript。

```sh
git clone https://github.com/kallcurry/NBA.git
cd NBA
make test
make package
```

`dist/` 中包含 Windows ZIP、Linux DEB 和 `SHA256SUMS`。Windows 使用 WebView2，Linux 使用 GTK 3 和 WebKitGTK。应用启动时在本机 `127.0.0.1:45327` 运行数据服务，同一时间只能启动一个实例。可用 `courtside -serve` 单独运行服务以排查问题。

</details>

---

场边是非官方球迷项目。项目代码采用 [MIT 许可](./LICENSE)。[第三方组件及字体](./licenses)、球队标识、球员肖像和比赛数据的权利归各自权利人所有。
