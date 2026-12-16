# NHL Automation Helm Chart

Helm chart to deploy [NHL Automation](../../README.md) on Kubernetes.

> [!NOTE]
> The chart runs a single replica (`replicas: 1`, `Recreate` strategy) so game events never trigger duplicate webhook calls.

## Install

### 1. With a custom `values.yaml`

Create a `my-values.yaml` file:

```yaml
image:
  tag: "1.0.2"
  # Optional: pin to a specific digest from GHCR
  digest: "sha256:0a65a1371fff4e4a366d547f94358693147291b3d4b18b13a4835f876a48ccfc"

config:
  teamAbbrName: "MTL"
  checkIntervalSeconds: 10

secrets:
  gameStartWebhookUrl: "http://homeassistant.local:8123/api/webhook/aaaa"
  goalWebhookUrl: "http://homeassistant.local:8123/api/webhook/bbbb"
  shoutrrrNotificationUrl: "discord://token@id"
```

Install the chart from GHCR:

```sh
helm install nhl-automation oci://ghcr.io/seaweedbraincy/charts/nhl-automation \
  --version 1.0.2 \
  -n nhl --create-namespace \
  -f my-values.yaml
```

*(Or replace `oci://... --version ...` with `./charts/nhl-automation` to install from a local clone.)*

### 2. With an existing Kubernetes Secret (GitOps / ExternalSecrets)

If you manage secrets outside Helm, create a `Secret` containing these keys:

- `GAME_START_WEBHOOK_URL`
- `GOAL_WEBHOOK_URL`
- `SHOUTRRR_NOTIFICATION_URL`

Then reference it via `secrets.existingSecret`:

```sh
helm install nhl-automation oci://ghcr.io/seaweedbraincy/charts/nhl-automation \
  --version 1.0.2 \
  -n nhl --create-namespace \
  --set config.teamAbbrName="MTL" \
  --set secrets.existingSecret="my-nhl-secrets"
```

## Upgrade & Uninstall

```sh
# Upgrade
helm upgrade nhl-automation oci://ghcr.io/seaweedbraincy/charts/nhl-automation \
  --version 1.0.2 \
  -n nhl \
  -f my-values.yaml

# Uninstall
helm uninstall nhl-automation -n nhl
```

## Values

| Key | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `image.repository` | string | `"ghcr.io/seaweedbraincy/nhl-automation"` | Container image repository. |
| `image.pullPolicy` | string | `"IfNotPresent"` | Image pull policy. |
| `image.tag` | string | `""` | Overrides the image tag (defaults to `Chart.appVersion`). |
| `image.digest` | string | `""` | Optional SHA256 digest (e.g. `"sha256:..."`) appended to the image tag. |
| `imagePullSecrets` | list | `[]` | Registry pull secrets for private mirrors. |
| `nameOverride` | string | `""` | Override the chart name. |
| `fullnameOverride` | string | `""` | Override the full resource name prefix. |
| `config.teamAbbrName` | string | `"MTL"` | 3-letter NHL team abbreviation (`MTL`, `TOR`, `BOS`, `EDM`, etc.). |
| `config.checkIntervalSeconds` | int | `10` | Polling interval in seconds during a live game (**5–10s minimum recommended**). |
| `secrets.existingSecret` | string | `""` | Name of a pre-created `Secret` to use instead of creating one. |
| `secrets.gameStartWebhookUrl` | string | `""` | Webhook URL called on game start (required if `existingSecret` is empty). |
| `secrets.goalWebhookUrl` | string | `""` | Webhook URL called when your team scores (required if `existingSecret` is empty). |
| `secrets.shoutrrrNotificationUrl` | string | `""` | [Shoutrrr](https://shoutrrr.nickfedor.com) URL for error alerts (required if `existingSecret` is empty). |
| `podAnnotations` | object | `{}` | Extra annotations added to the Pod. |
| `podSecurityContext` | object | non-root (`65532`), `RuntimeDefault` seccomp | Pod-level security context. |
| `securityContext` | object | read-only rootfs, drop `ALL`, `RuntimeDefault` seccomp | Container-level security context. |
| `resources` | object | `10m`/`16Mi` req, `100m`/`64Mi` lim | CPU/memory requests and limits. |
| `nodeSelector` | object | `{}` | Node labels for pod assignment. |
| `tolerations` | list | `[]` | Tolerations for pod assignment. |
| `affinity` | object | `{}` | Affinity rules for pod assignment. |
