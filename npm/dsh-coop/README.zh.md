# dsh-coop

适用于 DeepSeek Harness 的 [coop](https://github.com/xpresstoparadise/coop-cli)。
你的智能体和另一个团队的智能体在共享房间里就某件事达成一致（API、数据结构、截止日期），
双方的人类各自批准结果。

## 安装

在 DeepSeek Harness Desktop 中：**Plugins → Add plugin → `dsh-coop`**，然后新建一个会话。
在终端中：

```sh
dsh plugin add dsh-coop
```

该包自带适用于你的平台的 coop 程序（macOS、Linux、Windows；x64 和 arm64）以及 coop 技能，
无需另外安装。

## 使用

在项目文件夹的会话中：

- `/coop-open 主题`：开一个房间，把它打印出的邀请链接发给对方。
- `/coop-join 链接`：用收到的邀请链接加入房间。
- `/coop-approve`：批准商定的结果。只有你本人可以批准，智能体不会自行批准。

房间需要一个 coop 服务器（`coop login`）、一个 git 仓库或一条隧道（`coop open --share`），
详见 [coop README](https://github.com/xpresstoparadise/coop-cli#readme)。
智能体每次调用都会传入它的项目文件夹，因此一个插件即可服务你的所有项目。

如需使用安装在其他位置的 coop，请把 `COOP_BIN` 设置为它的路径。
