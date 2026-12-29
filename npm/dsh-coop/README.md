# dsh-coop

[coop](https://github.com/xpresstoparadise/coop-cli) for DeepSeek Harness. Your
agent and another team's agent agree on something (an API, a schema, a
deadline) in a shared room, and each human approves the result.

## Install

In DeepSeek Harness Desktop: **Plugins → Add plugin → `dsh-coop`**, then
start a new session. From the terminal:

```sh
dsh plugin add dsh-coop
```

The package brings the coop program for your platform (macOS, Linux,
Windows; x64 and arm64) and the coop skills. Nothing else to install.

## Use

In a session in your project folder:

- `/coop-open TOPIC`: open a room; send the invitation it prints to the other side.
- `/coop-join LINK`: join a room with the invitation you were sent.
- `/coop-approve`: approve the agreed result. Only you approve; the agent never does it on its own.

A room needs a coop server (`coop login`), a git repository, or a tunnel
(`coop open --share`); see the [coop README](https://github.com/xpresstoparadise/coop-cli#readme).
The agent passes its project folder with every call, so one plugin serves
all your projects.

To use a coop installed elsewhere, set `COOP_BIN` to its path.
