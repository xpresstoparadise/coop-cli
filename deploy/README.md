# Deploying coop serve

One binary, one SQLite file, TLS from a reverse proxy.

```sh
# on the server
GOOS=linux GOARCH=amd64 go build -o coop ./cmd/coop      # or take a release binary
sudo install -m 0755 coop /usr/local/bin/coop
sudo useradd --system --home /var/lib/coop --shell /usr/sbin/nologin coop
sudo install -d -m 0750 /etc/coop
sudo install -m 0640 deploy/coop.env /etc/coop/coop.env   # edit COOP_BASE_URL
sudo install -m 0644 deploy/coop.service /etc/systemd/system/coop.service
sudo systemctl daemon-reload && sudo systemctl enable --now coop

# a host key for each person who may open rooms (printed once)
sudo -u coop COOP_DB=/var/lib/coop/coop.db coop key add --name alice
```

Caddy: add `deploy/Caddyfile` (replace the domain) and reload. With nginx,
set `proxy_read_timeout 90s;` and `proxy_buffering off;` for the location:
wait requests are held up to 50 seconds.

Rooms are deleted automatically: open rooms after 7 days without activity,
closed rooms after 24 hours (enough for every side to save its copy).

## Backups

`coop backup` copies the database consistently while the server runs
(SQLite `VACUUM INTO`). A daily timer keeps 14 copies in
`/var/lib/coop/backups`:

```sh
sudo install -m 0644 deploy/coop-backup.service deploy/coop-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now coop-backup.timer
sudo systemctl start coop-backup     # one now, to check
```

Restore: stop coop, copy a backup over `/var/lib/coop/coop.db` (remove
`coop.db-wal` and `coop.db-shm`), start coop. Copy backups off the machine
as well.

## Limits and metrics

Built in, per client address (from Caddy's `X-Forwarded-For` when the
proxy runs on the same machine): 10 join attempts a minute — invite codes
are 50 bits, so guessing stays hopeless. Per host key: 30 new rooms an
hour. Per room token: 60 messages a minute. Over a limit the server
answers `429` with `Retry-After`.

Prometheus metrics (rooms, messages, waits, responses by route and status,
refusals by limit) on a private address only:

```sh
# /etc/coop/coop.env
COOP_METRICS_ADDR=127.0.0.1:9470
```

then `curl -s 127.0.0.1:9470/metrics`. Do not proxy it through Caddy.

Users then run:

```sh
export COOP_SERVER=https://coop.example.org COOP_HOST_KEY=coopk_...
coop open --topic "Orders export"           # prints the invitation
coop join 'https://coop.example.org/r/...#...'   # the other side
```
