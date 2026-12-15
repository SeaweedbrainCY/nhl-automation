<div align="center">
  <img src="docs/img/nhl-automation-logo.png" alt="NHL Automation Logo" width="200" />

  # NHL Automation

  Trigger your smart home when puck drops and when your team scores.

  [![Docker Image](https://img.shields.io/badge/ghcr.io-seaweedbraincy%2Fnhl--automation-blue?logo=docker)](https://github.com/SeaweedbrainCY/nhl-automation/pkgs/container/nhl-automation)
  [![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE.md)
</div>

---

**NHL Automation** is a lightweight container that polls the NHL API for a team you follow and fires HTTP `POST` webhooks on live game events. Built mainly with **Home Assistant (HAOS)** in mind—flash your living room lights red, trigger a goal horn, or set your game-night scene automatically.

## Features

- **Game Start Trigger** — Calls a webhook as soon as your team's game starts.
- **Goal Trigger** — Calls a webhook every time your watched team scores.
- **Sleep-Aware Polling** — Checks once an hour on off-days, sleeps until puck drop on game days, and only polls actively while the game is live.
- **Failure Alerts** — Sends error notifications via [Shoutrrr](https://shoutrrr.nickfedor.com) (Discord, Telegram, Gotify, Ntfy, Pushover, etc.) if the NHL API or your webhook fails.
- **Multi-Arch Docker Image** — Tiny distroless image built for `linux/amd64` and `linux/arm64` (Raspberry Pi / home server friendly).

*More triggers (period start/end, game win, opponent goals, etc.) are planned for future releases.*

## Quick Start

> [!IMPORTANT]
> Pinning the image to a version and SHA256 digest is recommended (e.g. `ghcr.io/seaweedbraincy/nhl-automation:1.0.2@sha256:0a65a1371fff4e4a366d547f94358693147291b3d4b18b13a4835f876a48ccfc`).
> Available versions and digests are listed [in the GHCR registry](https://github.com/SeaweedbrainCY/nhl-automation/pkgs/container/nhl-automation).

### Docker Compose (recommended)

```yaml
services:
  nhl-automation:
    image: ghcr.io/seaweedbraincy/nhl-automation:latest
    container_name: nhl-automation
    restart: unless-stopped
    environment:
      TEAM_ABBR_NAME: "MTL"
      CHECK_INTERVAL_TIME_SECOND: "10"
      GAME_START_WEBHOOK_URL: "http://homeassistant.local:8123/api/webhook/aaaa"
      GOAL_WEBHOOK_URL: "http://homeassistant.local:8123/api/webhook/bbbb"
      SHOUTRRR_NOTIFICATION_URL: "discord://token@id"
```

### Docker CLI

```sh
docker run -d \
  --name nhl-automation \
  --restart unless-stopped \
  -e TEAM_ABBR_NAME="MTL" \
  -e CHECK_INTERVAL_TIME_SECOND="10" \
  -e GAME_START_WEBHOOK_URL="http://homeassistant.local:8123/api/webhook/aaaa" \
  -e GOAL_WEBHOOK_URL="http://homeassistant.local:8123/api/webhook/bbbb" \
  -e SHOUTRRR_NOTIFICATION_URL="discord://token@id" \
  ghcr.io/seaweedbraincy/nhl-automation:latest
```

### Kubernetes

Keep `replicas: 1` so webhooks aren't triggered multiple times per event.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: nhl-automation-secrets
type: Opaque
stringData:
  GAME_START_WEBHOOK_URL: "http://homeassistant.local:8123/api/webhook/aaaa"
  GOAL_WEBHOOK_URL: "http://homeassistant.local:8123/api/webhook/bbbb"
  SHOUTRRR_NOTIFICATION_URL: "discord://token@id"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nhl-automation
  labels:
    app: nhl-automation
spec:
  replicas: 1
  strategy:
    type: Recreate
  selector:
    matchLabels:
      app: nhl-automation
  template:
    metadata:
      labels:
        app: nhl-automation
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
      containers:
        - name: nhl-automation
          image: ghcr.io/seaweedbraincy/nhl-automation:latest
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: ["ALL"]
          env:
            - name: TEAM_ABBR_NAME
              value: "MTL"
            - name: CHECK_INTERVAL_TIME_SECOND
              value: "10"
          envFrom:
            - secretRef:
                name: nhl-automation-secrets
```

## Configuration

All configuration is passed through environment variables:

| Variable | Required | Default | Description |
| :--- | :---: | :---: | :--- |
| `TEAM_ABBR_NAME` | Yes | — | 3-letter NHL team abbreviation (e.g. `MTL`, `TOR`, `BOS`, `EDM`). |
| `GAME_START_WEBHOOK_URL` | Yes | — | URL called (`HTTP POST`) when the game begins. |
| `GOAL_WEBHOOK_URL` | Yes | — | URL called (`HTTP POST`) whenever your team scores. |
| `SHOUTRRR_NOTIFICATION_URL` | Yes | — | Notification URL for error alerts. See [Nicholas Fedor's Shoutrrr docs](https://shoutrrr.nickfedor.com) for supported services and URL formats. |
| `CHECK_INTERVAL_TIME_SECOND` | No | `5` | Delay in seconds between NHL API requests during a live game. **5–10s minimum is recommended.** |

## Home Assistant Setup

In Home Assistant, create an automation using a **Webhook** trigger (`POST` enabled). NHL Automation sends an empty `application/json` `POST` request to the configured URL:

```yaml
alias: "NHL - Goal Scored!"
triggers:
  - trigger: webhook
    webhook_id: nhl_goal
    allowed_methods:
      - POST
    local_only: true
actions:
  - action: light.turn_on
    target:
      entity_id: light.living_room
    data:
      color_name: red
      flash: long
```

## Disclaimer

This project uses the undocumented public NHL web API and is not affiliated with or endorsed by the NHL.

- **API Stability:** The NHL can change or break their API at any time. I am not responsible if an upstream change breaks your automations.
- **Rate Limiting & Fair Use:** I am not responsible for any API abuse, IP bans, or rate-limiting resulting from your setup. It is recommended `CHECK_INTERVAL_TIME_SECOND` set to **at least 5 to 10 seconds** between requests. 

## License

[MIT](LICENSE.md)
