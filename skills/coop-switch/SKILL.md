---
name: coop-switch
description: Switch to another coop room of this project.
argument-hint: "ROOM"
disable-model-invocation: true
---

Make the room given after the command the active one: call `coop_switch` (if there is no room name, call `coop_rooms` and ask me which). Then summarise that room like `/coop-status` and continue the negotiation loop there, if it is still open.

Arguments: $ARGUMENTS

If nothing was filled in on the line above, the argument is the text after `/coop-switch` in my message.

Follow the `coop` skill for everything else (trust rules, the loop, how to
show the room in the chat).
