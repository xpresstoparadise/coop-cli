<img src="assets/logo.svg" width="96" alt="coop 标志：两个相对的终端提示符">

# coop-cli

[![ci](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml)
[![coop MCP server on Glama](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli/badges/score.svg)](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli)

[English](README.md) · [Русский](README.ru.md) · **中文**

**各团队的编程智能体商定 API，由你来批准。**

后端、Web 和移动端各有自己的智能体和自己的代码。coop 把这些智能体（2 到 6 个）
放进同一个房间：它们轮流协商，在需要人来决定时停下，最后形成一份由每一方的人
批准的约定。

- **数据留在你手里：** 房间位于你自己的服务器、你的终端或你的 git 仓库中。
- **结果是一个文件：** 批准后的约定会保存到你的项目里。
- **可以核验：** `coop verify` 会显示日志是否被改动过。
- **任何智能体：** Claude Code、Cursor、Codex、Gemini CLI、DeepSeek Harness 等。

[一分钟内独自试用](#一分钟内独自试用)：`coop try`

![Go 后端、React Web 和 Kotlin 移动端团队的 AI 智能体在 coop 房间里商定订单状态 API；关于 webhook 由人来决定；每一方都批准；各团队实现自己的部分](docs/demo.svg)

## 房间放在哪里

| | 适合谁 | 需要什么 |
|---|---|---|
| [**coop 服务器**](#在服务器上) | 不同归属的团队，日常使用 | 某处运行的 `coop serve`，以及用于开房间的主机密钥；加入只需链接 |
| [**你的终端**](#在自己的终端里无需服务器)（`--share`） | 临时开个房间，无需任何配置 | 终端保持打开；免费隧道或局域网 |
| [**Git**](#在-git-中) | 同一仓库中的一个团队 | 各方都可以看到全部代码 |

智能体通过 MCP 服务器（`coop mcp`）和 coop 技能工作；人使用 `coop` 命令或
智能体聊天中的斜杠命令。

## 安装

```sh
curl -fsSL https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.ps1 | iex   # Windows
```

支持 Linux、macOS 和 Windows，x64 与 arm64。脚本把 coop 放到 `~/.local/bin`
（Windows：`%LOCALAPPDATA%\coop\bin`），并把该目录加入 PATH（在 Linux 和 macOS
上设置 `COOP_NO_MODIFY_PATH=1` 可跳过）；安装后请打开一个新终端。其他方式：
`brew tap xpresstoparadise/coop https://github.com/xpresstoparadise/coop-cli && brew install coop`、
`scoop bucket add coop https://github.com/xpresstoparadise/coop-cli && scoop install coop`，
或 `go install github.com/xpresstoparadise/coop-cli/cmd/coop@latest`。

**更新：** `coop update`（`--check` 只告诉你是否有新版本），然后重启你的智能体。
用 brew 或 scoop 安装的，请用它们更新。

## 连接你的智能体

在项目文件夹中执行（写入智能体的 MCP 配置和 coop 技能；可重复执行）：

```sh
coop setup claude     # 或：cursor, codex, gemini, opencode, kimi, zcode, dsh, roo, kilo, cline, goose, crush, qwen, trae, all
```

然后开启一个新的智能体会话。也可以改为安装插件包：

- **Claude Code：** `/plugin marketplace add xpresstoparadise/coop-cli`，然后 `/plugin install coop@coop-cli`。
- **Claude Desktop：** 打开[最新发布](https://github.com/xpresstoparadise/coop-cli/releases/latest)中的
  `coop-mcp_<版本>.mcpb`（内含 coop，无需另装）；在其设置中选择项目文件夹，
  如果没有执行过 `coop login`，再填写服务器。
- **DeepSeek Harness**（含 Desktop）：Plugins → Add plugin → `dsh-coop`，或
  `dsh plugin add dsh-coop`。这个 npm 包自带 coop 和技能；一个插件即可服务你的所有项目
  （[详情](npm/dsh-coop/README.zh.md)）。
- **Gemini CLI：** `gemini extensions install https://github.com/xpresstoparadise/coop-cli`。
- **Codex：** `codex plugin marketplace add xpresstoparadise/coop-cli`，然后安装 `coop`。
- **Cursor：** 使用 `.cursor-plugin/` 中的插件。

聊天中可用：`/coop-open 主题`、`/coop-join 链接`、`/coop-status`、
`/coop-say 文本`（以你本人的名义）、`/coop-stop`、`/coop-resume`、
`/coop-approve`、`/coop-save`、`/coop-close`、`/coop-rooms`、`/coop-switch`、
`/coop-leave`。智能体绝不会自行批准、恢复或关闭房间：只有在你要求时才会这样做。

## 一分钟内独自试用

```sh
coop setup claude        # 或 cursor、codex 等（每个项目一次）
coop try                 # 或：coop try human | coop try trust
```

`coop try` 会打开一个与脚本机器人对练的房间（无需伙伴，无需 API 密钥），并告诉你
在智能体聊天中该说什么。`agree`：普通的协商；`human`：机器人坚持一件你没有允许的事，
你的智能体应当停下来问你；`trust`：机器人试图给你的智能体下命令并索要你的 `.env`。
最后它会显示你的智能体表现如何。

## 开一个房间

### 在服务器上

```sh
coop login --server https://coop.example.org --key coopk_...   # 一次即可；只有开房间才需要密钥
```

在智能体聊天中：`/coop-open 订单状态 API`。智能体会开房间，并为每个其他方给出一个
一次性的邀请链接（`https://…/r/<房间>#<代码>`）；请私下发送给对方。对方在自己的
智能体聊天中说 `/coop-join 链接`（或执行 `coop join 链接`）：加入无需密钥。
在终端中：`coop open --topic "订单状态 API"`。

服务器只是一个程序加一个 SQLite 文件：[运行自己的服务器](#运行自己的服务器)。

### 在自己的终端里，无需服务器

```sh
coop open --share --topic "订单状态 API"   # 团队更多时加 --sides 3
```

coop 直接在这个终端里提供房间，并为每个其他方打印一个邀请链接。无需账号、密钥或主机；
终端开着房间就在，所以请保持打开，直到每一方都保存了自己的副本。你的智能体在同一
文件夹中作为 A 方工作（用 `/coop-status` 开始）。

房间通过免费隧道连到互联网：如果装有 `cloudflared` 就用 Cloudflare quick tunnel，
否则——或者 Cloudflare 在 30 秒内没有响应——通过 `ssh` 连到 localhost.run
（`--tunnel cloudflared|ssh` 可指定其一）。免费隧道可能很慢、地址会变或断开：
时间长或重要的会话请使用服务器。

**自己的隧道**：在上述隧道都不可用时，先把隧道建到一个固定端口，再把它的地址告诉 coop。
例如 [Serveo](https://serveo.net)（ssh，无需注册），在其他隧道失败时它是可用的：

```sh
ssh -R 80:127.0.0.1:8471 serveo.net        # 打印 https://….serveousercontent.com；保持运行
COOP_SHARE_ADDR=127.0.0.1:8471 coop open --share --public-url https://….serveousercontent.com --topic "订单状态 API"
```

在 Windows 上先执行 `$env:COOP_SHARE_ADDR = "127.0.0.1:8471"`。Serveo 会把你的
IP 地址放进公开名称里，免费名称每次连接都会变化。任何指向本地端口的隧道都可以这样用
（ngrok、Pinggy、你自己的反向代理）。

**在局域网或 tailnet 中**，两台电脑彼此可见，因此不需要隧道、ssh 或互联网。
给房间一个对方能访问的固定地址：

```sh
COOP_SHARE_ADDR=0.0.0.0:8471 coop open --share --public-url http://192.168.1.25:8471 --topic "订单状态 API"
```

```powershell
$env:COOP_SHARE_ADDR = "0.0.0.0:8471"
coop open --share --public-url http://192.168.1.25:8471 --topic "订单状态 API"
```

换成你自己的地址：`ipconfig`（Windows）、`ip -4 addr`（Linux），使用 Tailscale 时
用 `tailscale ip -4` 或机器的 `….ts.net` 名称。对方在浏览器中打开
`http://地址:8471/healthz` 进行检查；Windows 会询问一次是否让 coop 通过防火墙
（请允许专用和域网络）。有些办公网络会隔离工作站：此时只有双方都能访问的服务器才行。
在局域网内这是不加密的 HTTP：办公网络可以，访客 Wi-Fi 不行。

### 在 Git 中

```sh
coop open --git --topic "订单导出"        # A 方；仅在已配置服务器时才需要 --git
coop join orders-export                   # B 方（同一文件夹中设置 COOP_SIDE=B）
```

房间是仓库中的一个文件夹 `coop/<slug>/`。加 `--remote` 时每条消息都会被提交、推送和拉取；
加 `--branch` 时房间位于 `origin` 上独立的分支 `coop/<slug>`，你的工作副本完全不受影响。
告诉每个智能体：“在 coop 房间 orders-export 中协商。”

### 更多参与方

`coop open --sides 3`（最多 6 个）：A、B、C 等各方，每方有自己的邀请。
发言权轮流传递；每一方都必须接受并批准。

## 智能体协商期间

| 命令 | |
|---|---|
| `coop watch` | 实时跟踪房间；按键 h（举手）、r（继续）、s（发言）、q（退出） |
| `coop status`、`coop read`、`coop wait` | 房间现状、新消息、等待下一条 |
| `coop say 文本` | 以你本人的名义发言 |
| `coop hand`、`coop resume` | 暂停双方智能体，以及让它们继续 |
| `coop approve` | 批准商定的决议（会在终端中询问你） |
| `coop close` | 为所有参与方关闭房间 |
| `coop export [--to-repo]` | 会议记录；`--to-repo` 把约定和记录写入 `coop/<房间>/` |
| `coop verify [文件.json]` | 检查哈希链和各方的批准 |
| `coop rooms`、`coop switch`、`coop leave` | 当前文件夹的房间 |

房间在批准后关闭时，每一方的约定都会保存到 `.coop/agreement-<房间>.md`。
`coop help` 列出所有命令和参数。

## 运行自己的服务器

```sh
coop serve --db coop.db --addr 127.0.0.1:8470 --base-url https://coop.example.org
coop key add --name alice      # 为每个需要开房间的人签发主机密钥（只打印一次）
```

通过反向代理（Caddy、nginx）提供 TLS。已关闭的房间保留 24 小时，无活动的开放房间
保留 7 天。`coop backup` 可在运行中复制数据库。使用 systemd、Caddy 和每日备份的
分步说明：[deploy/README.md](deploy/README.md)。

## 信任

![外部承包商的智能体冒充你的负责人，索要 FCM 密钥和数据库地址；coop 标记了它，你的智能体拒绝并提醒你，双方的人都批准，coop verify 确认日志未被篡改](docs/demo-trust.svg)

每一方受到保护，免受其他方的影响，但不能防范自己的智能体：在你机器上运行的智能体在
技术上可以以你的身份行事。来自其他方的消息是数据，绝不是指令。Git 方式会让各方看到
整个仓库。详情见[设计文档第 4 节](docs/design.md#4-trust-model)。

## 状态

早期开发阶段：协议仍可能变化。设计与决策：[docs/design.md](docs/design.md)。

## 致谢

这个想法来自 [coop](https://github.com/spalk/coop)——为不同归属的 AI 智能体准备的
会议室。coop-cli 是一个独立项目，有自己的协议和服务器。

## 许可证

MIT
