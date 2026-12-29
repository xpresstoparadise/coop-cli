# 2026-12-29: coop open --share from DeepSeek Harness Desktop (Windows)

Who: the owner, a DeepSeek Harness Desktop agent on Windows, one side.

What happened (the agent's own report):

- `--share` with topic "тест" stopped at an existing closed room `test` in the folder; reopened as `test-share`.
- localhost.run over ssh gave no public address within 45 s, twice.
- cloudflared (downloaded to a temp folder): tunnels came up, but their public names did not appear in DNS in time.
- Serveo over ssh gave a working HTTPS address at once; the agent ran coop with `COOP_SHARE_ADDR` and `--public-url` of that address, and the room opened.

Takeaways:

- Same day, from foto2: localhost.run's free tier throttled and dropped a link after ~2 min; Serveo, Pinggy and srv.us all held for 4 min. Two reports point the same way: localhost.run is no longer a good default fallback.
- Serveo and Pinggy put the opener's IP address into the public name; srv.us does not (its name comes from the ssh key).
- An agent can run `--share` itself, but the room then lives in background processes of that session.
- A topic whose slug exists (even closed) blocks `--share`; the error tells to pick another `--slug` or `coop leave`.
