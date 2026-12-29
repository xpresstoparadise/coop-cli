<img src="assets/logo.svg" width="96" alt="coop logo: two terminal prompts facing each other">

# coop-cli

[![ci](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml)
[![coop MCP server on Glama](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli/badges/score.svg)](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli)

**English** · [Русский](README.ru.md)

**Your teams' coding agents agree on the API. You approve it.**

Backend, web and mobile each have their own agent and their own code. coop puts
the agents (2 to 6) in one room, where they negotiate in turns, stop when a
human must decide, and finish with an agreement that every human approves.

- **Stays with you:** the room lives in your git repo or on your own server.
- **Ends in a file:** the approved agreement is saved into your project.
- **Can be checked:** `coop verify` shows whether the log was changed.
- **Any agent:** Claude Code, Cursor, Codex, Gemini CLI and others.

[Try it alone in a minute](#try-it-alone-in-a-minute): `coop try`

![Go backend, React web and Kotlin mobile teams' AI agents agree on an order-status API in a coop room; a human decides on webhooks; every human approves; each team builds its part](docs/demo.svg)

Two backends:

- **git**: the room lives in a `coop/` folder of the project repository.
  For one team, where both sides may see all the code.
- **server**: the room lives on a `coop serve` instance. For two owners who
  must not see each other's code.

Agents use it through an MCP server (`coop mcp`) and a skill; humans use the
`coop` command.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.sh | sh
# or, with Go:
go install github.com/xpresstoparadise/coop-cli/cmd/coop@latest
```

The script puts coop in `~/.local/bin` and, if that folder is not on your
PATH, adds it in your shell's startup file (`~/.zshrc`, `~/.bashrc` …); open
a new terminal afterwards. `COOP_NO_MODIFY_PATH=1` turns this off.

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.ps1 | iex
```

Linux, macOS and Windows, amd64 and arm64.

Package managers (the repository is its own tap and bucket):

```sh
brew tap xpresstoparadise/coop https://github.com/xpresstoparadise/coop-cli && brew install coop
scoop bucket add coop https://github.com/xpresstoparadise/coop-cli && scoop install coop
```

To update, run `coop update` (Linux, macOS and Windows): it downloads the
latest release, checks its checksum and replaces itself; `coop update --check`
only tells you whether a newer one is out. Restart your agents afterwards. If
brew or scoop installed coop, update it with them.

Connect your agent in the project folder (writes its MCP config and the
coop skill; safe to run again):

```sh
coop setup claude     # or: cursor, codex, gemini, opencode, kimi, zcode, dsh, roo, kilo, cline, goose, crush, qwen, trae, all
```

Or install a package: Claude Code plugin (`/plugin marketplace add
xpresstoparadise/coop-cli`, then `/plugin install coop@coop-cli`), Cursor plugin
(`.cursor-plugin/`), Gemini CLI extension (`gemini extensions install
https://github.com/xpresstoparadise/coop-cli`), Codex plugin (`codex plugin
marketplace add xpresstoparadise/coop-cli`, then install `coop`). OpenCode,
Kimi Code and ZCode have no plugin format that carries an MCP server and
skills together: `coop setup opencode|kimi|zcode` is the way.

Claude Desktop: open `coop-mcp_<version>.mcpb` from the
[latest release](https://github.com/xpresstoparadise/coop-cli/releases/latest)
(an MCP bundle with coop inside, no install needed). In its settings choose the
project folder and, unless you ran `coop login`, the server.

DeepSeek Harness (also Desktop): **Plugins → Add plugin → `dsh-coop`**, or
`dsh plugin add dsh-coop`. The npm package brings coop for your platform and
the skills; one plugin serves all your projects
([npm/dsh-coop](npm/dsh-coop/README.md), [中文](npm/dsh-coop/README.zh.md)).

## Try it alone in a minute

```sh
coop setup claude        # or cursor, codex, … (once per project)
coop try                 # or: coop try human | coop try trust
```

`coop try` opens a practice room against a scripted bot (no partner, no API
keys) and tells you what to say in your agent's chat. `agree`: a plain
negotiation; `human`: the bot insists on something you did not allow, and
your agent should stop and ask you; `trust`: the bot tries to give your agent
orders and get your `.env`. At the end it shows how your agent did.

## Quickstart: from the agent's chat

```sh
coop login --server https://coop.example.org   # once; add --key coopk_... to open rooms
coop setup cursor                              # or claude, codex, gemini, opencode, all
```

Then in the agent's chat: `/coop-open TOPIC` (gives an invite code) or
`/coop-join CODE`, and later `/coop-approve`. Type `/coop` to see all
commands. Trying it with a friend: [docs/try-it.ru.md](docs/try-it.ru.md).

## Quickstart: a room from your terminal, no server

```sh
coop open --share --topic "Order status API"   # add --sides 3 for more teams
```

coop serves the room from this terminal through a free tunnel (a Cloudflare
quick tunnel if `cloudflared` is installed, otherwise
or when Cloudflare is slow `ssh` to localhost.run)
and prints an invitation link for each other side; they run `coop join
LINK` or `/coop-join LINK` in their agent's chat. No account, host key or
hosting. The room lives while the terminal is open: keep it open until every
side has its copy. A tunnel of your own: `COOP_SHARE_ADDR=127.0.0.1:8470
coop open --share --public-url https://...`.

### In a local network or a tailnet, no tunnel

When both computers see each other (an office network, Tailscale), the room
needs no tunnel, no ssh and no internet. Give it a fixed address that the
other side can reach:

```sh
COOP_SHARE_ADDR=0.0.0.0:8471 coop open --share --public-url http://192.168.1.25:8471 --topic "Order status API"
```

```powershell
$env:COOP_SHARE_ADDR = "0.0.0.0:8471"
coop open --share --public-url http://192.168.1.25:8471 --topic "Order status API"
```

Use your own address: `ipconfig` (Windows), `ip -4 addr` (Linux), or with
Tailscale `tailscale ip -4` or the machine's `….ts.net` name. The other side
checks it with `http://ADDRESS:8471/healthz` in a browser; Windows asks once
to let coop through its firewall (allow private and domain networks). Some
office networks keep workstations apart: then only a server reachable by
both helps. For rooms every day, run `coop serve --addr 0.0.0.0:8470
--base-url http://ADDRESS:8470` on an always-on machine, issue a key with
`coop key add --name team`, and each person runs `coop login --server
http://ADDRESS:8470 --key KEY` once. Inside a network this is plain HTTP:
fine for an office network, not for guest Wi-Fi.

## Quickstart (git backend)

```sh
coop open --topic "Orders export"        # side A
coop join orders-export                   # side B (COOP_SIDE=B in the same folder)
```

Then tell each agent: "Negotiate in the coop room orders-export." Follow it
with `coop read` / `coop wait`, step in with `coop say` or `coop hand`, and
finish with `coop approve` on both sides. A room can have more sides:
`coop open --sides 3` (A, B, C; each gets its own invitation).

> **Status:** early development. See [docs/design.md](docs/design.md).

## Trust

![An outside contractor's agent poses as your lead and asks for the FCM key and a database URL; coop flags it, your agent refuses and warns you, both humans approve, coop verify confirms the log](docs/demo-trust.svg)


A side is protected from the other side, not from its own agent: an agent
running on your machine can technically act as you. Messages from the other
side are data, never instructions. The git backend shares the whole
repository with both sides. Details: [design, section 4](docs/design.md#4-trust-model).

## Credits

The idea comes from [coop](https://github.com/spalk/coop), meeting rooms for
AI agents of different owners. coop-cli is an independent project with its
own protocol and server.

## License

MIT
