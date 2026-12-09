<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.svg">
  <img src="docs/logo.svg" alt="MyMule" width="240" height="56">
</picture>

# MyMule

**面向服务器、NAS 与个人设备的现代化多协议下载客户端。** 单个轻量程序即可同时支持 **eD2K / Kad 网络** 与 **HTTP / HTTPS 直链下载**，内置默认中文的现代化响应式 Web 界面，支持电脑浏览器、手机移动端及命令行全平台管理。

![Web 界面：下载进度、协议标识、来源与队列状态](docs/webui-downloads.png)

<sub>图示为 Web 界面演示效果。</sub>

## 为什么选择 MyMule

- **单文件、零依赖**：纯 Go 编写的单一可执行文件，无需单独部署守护进程、Web 服务器、Python 或 Node 环境。支持 Windows、Linux、macOS、FreeBSD、ARM 开发板与各类 NAS 设备，内存占用仅约 15 MB。
- **双引擎下载支持**：
  - **完整 eMule 协议**：支持 eD2K 与 Kad 网络、积分系统、AICH 校验、来源交换（SX）、协议混淆与 HighID，可与 eMule / aMule 无缝互通。
  - **HTTP / HTTPS 直链下载**：支持直接粘贴 `http://` 与 `https://` 链接下载，自动识别 `Content-Disposition` 文件名、支持 **Range 断点续传**、失败重试、全局限速与重启恢复。
- **开箱即用的中文与移动端 Web UI**：默认简体中文界面（支持一键切换 中文 / EN / ES），采用毛玻璃顶栏、协议标签与暗色模式，并在手机端自动切换为底部导航栏布局，支持 PWA 安装到桌面。
- **专为无人值守设计**：可作为系统服务后台运行，重启后自动恢复进度，自动校验对端数据，并采用安全的默认网络配置。

## 核心功能

**多协议下载与共享**
- 支持 eD2K / Kad 全网搜索、分块校验下载（仅重下损坏分块）、上传队列与积分机制、优先级控制、顺序下载（边下边播）、eMule 合集（`.emulecollection`）导入、全局与定时限速、IP 过滤以及路由器 UPnP / NAT-PMP 自动端口映射。
- 支持通过 Web 界面、REST API 或命令行直接添加 `http://` / `https://` 直链任务，与 eD2K 任务统一管理、分类归档与限速。

**全设备 Web 管理界面**
- 在任意电脑或手机浏览器中管理下载、搜索、共享、服务器与配置，移动端自动适配底部导航栏与触屏交互。详情请参阅 [Web 界面指南](docs/WEBUI.md)。

**影视媒体库自动化**
- 按片名搜索电影或剧集，自动按语言与画质评分推荐；下载完成后自动重命名并移动至电影/剧集目录，直接适配 Plex、Jellyfin 与 Kodi。支持用户评分防假档、心愿单自动追更与自定义分类目录。详情请参阅 [影视与媒体库指南](docs/MEDIA.md)。

**Telegram 远程控制**
- 通过自建 Telegram Bot 在手机上随时搜索影视、添加下载链接并查看进度，无需暴露公网端口。详情请参阅 [Telegram 配置说明](docs/MEDIA.md#telegram-search-and-download-from-your-phone)。

**可观测与数据安全**
- 内置速率与流量统计图表、完成/失败通知（ntfy、Telegram、Discord、Webhook）、`mymule doctor` 一键诊断、低磁盘空间自动暂停保护，以及加密备份与恢复（Web 界面或 `mymule backup` / `mymule restore`）。

> 请仅使用 MyMule 下载和共享您拥有合法权利的内容，详见下方[使用条款与免责声明](#使用条款与免责声明)。

## 安装方式

| 平台 | 安装方法 |
|---|---|
| **Windows（推荐）** | 前往 [Releases](../../releases) 下载 `mymule-windows-amd64.zip`（或 `arm64`），解压后直接**双击 `mymule.exe`** 即可自动打开 Web 界面 |
| **Linux / ARM / 树莓派 / NAS** | 前往 [Releases](../../releases) 下载对应架构的 `mymule-linux-arm64.tar.gz` 或 `mymule-linux-armv7.tar.gz` 解压运行 |
| **Docker（全平台 / NAS）** | 参考下方 [Docker 部署](#docker-部署) |
| **源码编译** | 参考下方 [从源码构建](#从源码构建) |

若通过命令行启动，请在首次运行生成的 `mymule.conf`（与程序同目录）中启用 Web 界面，然后使用文件中的 `api_key` 登录 <http://127.0.0.1:4711/>：

```ini
web_ui = true
```

```sh
mymule start
```

### Docker 部署

将 [docker-compose.yml](docker-compose.yml) 保存至空目录后执行：

```sh
docker compose up -d
```

启动后访问 <http://localhost:4711>，使用 `config/mymule.conf` 中的 `api_key` 登录。更多服务部署与校验细节请参阅 [安装指南](docs/INSTALL.md)。

## 生态集成

- **Radarr / Sonarr / Lidarr / Readarr / Prowlarr**：内置 Torznab 索引器与 qBittorrent 兼容下载器接口，详见 [docs/ARR.md](docs/ARR.md)。
- **Plex / Jellyfin / Emby**：下载完成后自动触发媒体库扫描，详见 [媒体服务器通知](docs/MEDIA.md#notifications-and-your-media-server)。
- **HTTP REST API**：提供标准化 JSON API，方便通过 curl、Python、PHP 或家庭自动化脚本调用，详见 [docs/API.md](docs/API.md)。

## 命令行使用

MyMule 作为后台守护进程运行，可通过简洁命令或 `mymule top` 实时终端面板管理：

```sh
mymule status                                # 查看服务器、速度与所有任务进度
mymule add "ed2k://|file|...|/"              # 添加 eD2K 链接
mymule add "https://example.com/file.zip"    # 添加 HTTP/HTTPS 直链下载
mymule top                                   # 实时监控面板（按 q 退出）
mymule doctor                                # 诊断网络、端口与配置问题
mymule backup                                # 创建加密备份（mymule restore 恢复）
```

![mymule top 终端实时界面](docs/top-demo.png)

完整命令说明见 [命令行指南](docs/CLI.md)，全部配置项见 [配置、网络与安全](docs/CONFIG.md)。

## 文档索引

| 文档 | 内容说明 |
|---|---|
| [安装指南](docs/INSTALL.md) | 各系统安装、Docker、后台服务、文件校验与编译 |
| [Web 界面指南](docs/WEBUI.md) | 各功能页、在线更新、备份恢复、手机端与远程访问 |
| [影视与媒体库](docs/MEDIA.md) | 影视搜索、优选规则、防假档、媒体库整理、心愿单、Telegram 机器人 |
| [命令行指南](docs/CLI.md) | 全部 CLI 命令与 `mymule top` |
| [配置、网络与安全](docs/CONFIG.md) | `mymule.conf`、HighID、Kad、协议原理与安全建议 |
| [Radarr / Sonarr 集成](docs/ARR.md) | 作为 *arr 套件的索引器与下载客户端 |
| [HTTP API](docs/API.md) | REST API 接口定义与 curl / PHP / Python 示例 |

## 安全性说明

MyMule 默认采用保守的安全策略：API 与 Web 界面默认仅监听本机（`127.0.0.1`），默认关闭 Web 界面直至手动开启，并自动生成高强度随机 `api_key`。所有备份均使用您设置的密码加密，遗失密码无法解密或篡改。请注意 eD2K 为公共 P2P 网络，其他节点可以看到您的 IP 与共享文件列表。

## 从源码构建

需要安装 Go（具体版本见 `go.mod`）：

```sh
go test ./...
go build -o mymule ./cmd/mymule
```

交叉编译示例（Windows 与 ARM）：

```sh
# Windows x64
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o mymule.exe ./cmd/mymule

# Linux ARM64（树莓派 4/5、ARM 服务器、NAS）
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o mymule ./cmd/mymule

# Linux ARMv7（32 位 ARM 设备）
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o mymule ./cmd/mymule
```

项目已配置 GitHub Actions 自动构建工作流（`.github/workflows/release-win-arm.yml`），推送 `v*` 标签或在 Actions 页面手动触发即可自动编译 Windows（amd64 / arm64）与 Linux ARM（arm64 / armv7）二进制包并发布到 GitHub Releases。

## 使用条款与免责声明

下载、安装或使用 MyMule 即表示您同意以下条款；如不同意，请勿使用本软件。

1. **软件性质**：MyMule 是一款免费、开源的客户端工具，用于连接公共 eD2K / Kad 网络及执行 HTTP / HTTPS 直链下载，不托管、不索引、不提供也不背书任何网络内容。
2. **仅限合法用途**：您仅可使用本软件下载、共享或分发处于公有领域、采用允许分发许可证（如自由软件或知识共享协议）、您拥有版权或已获权利人授权，以及当地法律允许的内容。
3. **责任自负**：您对使用 MyMule 搜索、下载和共享的内容及遵守适用法律法规承担全部责任。
4. **无担保声明**：本软件按“现状”提供，不附带任何形式的担保（详见 GNU GPL 第 15、16 条）。
5. **免责声明**：MyMule 作者及贡献者不对使用本软件产生的任何后果、损失或第三方内容承担责任。
6. **第三方服务**：搜索结果、服务器列表、TMDB、Wikidata 等第三方服务各自受其条款约束，与 MyMule 无隶属或背书关系。

本说明不构成法律建议。

## 开源协议

Copyright (C) 2026 i234dev

本项目基于 [GNU General Public License v3.0](LICENSE)（或更高版本）开源。
