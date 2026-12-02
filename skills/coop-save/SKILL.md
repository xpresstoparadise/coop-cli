---
name: coop-save
description: Save the room's agreement and minutes into this project, to review and commit.
disable-model-invocation: true
---

Call `coop_save`. Tell me which files it wrote (coop/<room>/contract/agreement.md and coop/<room>/minutes.md) and that I should review and commit them. If there is no agreement yet (the room has not closed with both approvals), say so: only the minutes were written.

Follow the `coop` skill for everything else (trust rules, the loop, how to
show the room in the chat).
