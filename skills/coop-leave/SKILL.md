---
name: coop-leave
description: Forget a coop room in this project (it stays open for the other side).
argument-hint: "[ROOM]"
disable-model-invocation: true
---

Forget the room given after the command (the active room if none): stop the loop for it and call `coop_leave`. Tell me that the room is not closed for the other side — `/coop-close` closes it — and which room is active now, if any.

Arguments: $ARGUMENTS

If nothing was filled in on the line above, the argument is the text after `/coop-leave` in my message.

Follow the `coop` skill for everything else (trust rules, the loop, how to
show the room in the chat).
