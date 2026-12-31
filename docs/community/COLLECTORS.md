# Collector control: plan

Manage every OpenTelemetry collector, in every cluster, from the SigNoz UI: what it scrapes, where it sends, and which secrets it uses.

Status: PR #16 (tables, cluster token, OpAMP endpoint), PR #17 (Prometheus sources, live value checks, encrypted UI secrets, Settings → Collectors UI), and PR #18 (full cluster config delivery, version history, restore, mTLS secret tracking, `k<id>:` key rotation, cluster-scoped status, and `$` escaping) are built. Remaining steps are tracked in [COLLECTORS-UI.md](COLLECTORS-UI.md) and [COLLECTORS-ENTERPRISE.md](COLLECTORS-ENTERPRISE.md). It replaces the "ingestion keys" item of Phase 3.

## Result

- Add a cluster in the UI, copy one install command, and see it turn to **Connected**.
- Add a Prometheus endpoint with a form, choose a secret for its login, test it, and apply it to one or more clusters.
- See every collector with its state, version and last contact.
- Go back to an earlier version of the settings with one click.

```
Cluster A                                   SigNoz cluster
┌──────────────────────────────┐            ┌────────────────────────────┐
│ secrets (files)              │            │ UI ── API ── SQL database  │
│    │                         │  control   │        │                   │
│ supervisor ── collector ─────┼──OpAMP────►│   OpAMP endpoint           │
│                  │           │            │                            │
│   scrapes Prometheus targets ┼──OTLP+key─►│ gateway ─► collector ─► ClickHouse
└──────────────────────────────┘            └────────────────────────────┘
```

Both connections start in the cluster, so a cluster needs no open port. They are separate: a wrong data endpoint stops the data, but the collector stays reachable and can be fixed from the UI.

## Tools

| Tool | License | Use it? | Reason |
|---|---|---|---|
| [opamp-go](https://github.com/open-telemetry/opamp-go) | Apache-2.0 | Yes, in the server | Already a dependency. Its README still calls it work in progress |
| [opampsupervisor](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/cmd/opampsupervisor) | Apache-2.0 | Yes, in each cluster | Runs a standard collector with remote settings. Supports headers and TLS, and can return to the last working settings. Alpha, so pin the version |
| [Collector contrib](https://github.com/open-telemetry/opentelemetry-collector-contrib) | Apache-2.0 | Yes, in each cluster | Has the `prometheus` receiver, which accepts a full Prometheus `scrape_config` |
| [External Secrets Operator](https://github.com/external-secrets/external-secrets) | Apache-2.0 | Optional | Copies secrets from a vault into Kubernetes Secrets |
| [OpenBao](https://github.com/openbao/openbao) | MPL-2.0 | Optional | A free vault, the open fork of HashiCorp Vault. Run it as its own service |
| [OpenTelemetry Operator](https://github.com/open-telemetry/opentelemetry-operator) | Apache-2.0 | Later | Its Target Allocator splits many scrape targets between collectors |
| [opampcommander](https://github.com/minuk-dev/opampcommander) | MIT | Read only | A complete OpAMP server, but very young and needs MongoDB. Useful as an example of groups |
| [OpenLIT](https://github.com/openlit/openlit) | Apache-2.0 | Read only | Contains an OpAMP server, but it belongs to a separate product and UI |
| [Grafana Alloy](https://github.com/grafana/alloy) | Apache-2.0 | No | Strong agent, but it has its own settings language and does not fit the OpAMP work we already have |

**Decision:** build the server and UI inside SigNoz, and run `opampsupervisor` with the standard collector in the clusters. Adding a second management product would mean a second database, login and UI.

**License rule:** `signoz-otel-collector` is AGPL-3.0. Use its image unchanged and never copy its code here. Everything in the clusters above avoids it.

## What exists today

| Part | Where |
|---|---|
| OpAMP server on port 4320 | `pkg/query-service/app/opamp` |
| Settings sent to the central collector (log pipelines) | `pkg/query-service/agentConf` |
| Table with each collector and its settings | `agent`, `pkg/types/opamptypes/agent.go` |
| API and page for ingestion keys, without a working backend | `/api/v2/gateway/...`, `pkg/types/gatewaytypes`, `/settings/ingestion-settings` |

Do not expose port 4320. It has these problems:

- It accepts every connection without a login.
- All collectors get the same settings.
- `RecommendLatestConfigToAll` stops at the first collector that is up to date, so the others get nothing.
- It keeps 50 collectors for an organization.

**Decision:** leave 4320 for the internal collector and add a new endpoint for clusters. This also keeps upstream files unchanged, so syncing stays easy.

## Secrets

The rule: **settings contain the path of a secret, never its value.**

Prometheus settings can read a login from a file. The file is read again when it is used, so a changed password needs no restart.

```yaml
receivers:
  prometheus:
    config:
      scrape_configs:
        - job_name: payments
          scrape_interval: 30s
          scheme: https
          metrics_path: /metrics
          static_configs:
            - targets: ["payments.prod.svc:9090"]
          authorization:
            type: Bearer
            credentials_file: /etc/signoz-secrets/payments-token
```

| Login type in the form | Fields to write |
|---|---|
| None | |
| Bearer token | `authorization.credentials_file` |
| User and password | `basic_auth.username`, `basic_auth.password_file` |
| OAuth2 | `oauth2.client_id`, `oauth2.client_secret_file`, `oauth2.token_url` |
| Client certificate | `tls_config.ca_file`, `cert_file`, `key_file` |

Where the file comes from:

1. **Kubernetes Secret (first version).** The user creates the Secret in the cluster and the UI stores only its name. SigNoz never sees the value. External Secrets Operator with OpenBao fits here with no extra code.
2. **Typed in the UI (later).** SigNoz stores the value encrypted. A small program of ours next to the collector fetches it with the cluster token and writes it to a memory-backed volume.

Rules for option 2:

- Encrypt with AES-GCM. The key comes from an environment variable or a file, never from the database. Do not use `pkg/query-service/utils/encryption`: it does not detect changed data.
- The API never returns a value after saving. The UI offers only **Replace** and **Delete**.
- A cluster can fetch only the secrets its own sources use.

Avoid `${env:NAME}` and `${file:path}` for secrets. The collector replaces them with the value, which can then appear in the settings it reports back. Receivers without a `_file` option, such as PostgreSQL, need them, so remove known secret fields on the server before storing reported settings.

## Data model

New tables, with migrations from `9002`:

| Table | Main columns |
|---|---|
| `collector_cluster` | `id`, `org_id`, `name`, `token_hash`, `data_endpoint`, `created_at` |
| `collector_instance` | `id`, `cluster_id`, `instance_uid`, `version`, `state`, `last_seen_at`, `last_error` |
| `collector_source` | `id`, `org_id`, `kind`, `name`, `spec` (JSON), `enabled` |
| `collector_source_cluster` | `source_id`, `cluster_id` |
| `collector_secret` | `id`, `org_id`, `name`, `kind`, `file_name`, `ciphertext` (empty for a Kubernetes Secret) |
| `collector_config_version` | `id`, `cluster_id`, `version`, `yaml`, `hash`, `state`, `created_by`, `created_at` |

## Server

New package `pkg/collectorfleet`, with types in `pkg/types/collectorfleettypes`.

1. **Endpoint:** attach `opamp-go` to the main HTTP server at `/api/v1/collectors/opamp`, so it uses the same TLS as the UI.
2. **Login:** check `Authorization: Bearer <cluster token>` in `OnConnecting`, and answer 401 when it is wrong. Store only a hash. The token gives the cluster and organization.
3. **Settings:** build the YAML for a cluster from its sources. Users never write YAML in the first version.
4. **Rollout:** save a version, send it, and set its state to `sent`, `applied` or `failed` from the collector's answer.

| API | Purpose |
|---|---|
| `GET, POST /api/v1/collectors/clusters` | List and add. Adding returns the token once |
| `GET, PUT, DELETE /api/v1/collectors/clusters/{id}` | One cluster |
| `POST /api/v1/collectors/clusters/{id}/token` | Replace the token |
| `GET, POST /api/v1/collectors/clusters/{id}/versions` | History, and return to an earlier version |
| `GET, POST, PUT, DELETE /api/v1/collectors/sources` | Sources |
| `POST /api/v1/collectors/sources/preview` | Generated YAML and errors, without saving |
| `GET, POST, PUT, DELETE /api/v1/collectors/secrets` | Names and types only, never values |

## UI

New page **Settings → Collectors**, for administrators, with three tabs.

**Clusters**

| Cluster | Collectors | State | Settings | Last contact |
|---|---|---|---|---|
| production | 3 | Connected | v12, applied | 10 s ago |
| staging | 1 | Failed | v13, returned to v12 | 1 min ago |

- **Add cluster** asks for a name and data endpoint, then shows a ready install command and waits for the first connection.
- A cluster opens on its collectors, sources, current YAML (read only) and version history with **Restore**.

**Sources**

- **Add source** starts with a type. The first version has Prometheus; host metrics, PostgreSQL, Redis and log files follow.
- The Prometheus form has: name, targets, path, HTTP or HTTPS, interval, login type, secret, clusters.
- **Preview** shows the YAML. **Apply** shows the result for each cluster.
- After applying, the source shows whether data arrives, using the `up` metric for its job.

**Secrets**

- Name, type, which sources use it, last change. Values are never shown.
- A secret in use cannot be deleted.

Use the existing pieces: `@signozhq/ui`, the generated API client, and the layout of `/settings/ingestion-settings`.

## Safety

- A cluster token connects one cluster and gives no access to the SigNoz API.
- Only administrators can change sources and secrets. A source can make a collector call any address inside its cluster, so treat it like deployment access.
- Accept only known fields, and only secret paths under `/etc/signoz-secrets/`. Reject other file paths and `${...}` in user input.
- Turn on `agent::automatic_config_rollback` in the supervisor; it is off by default.
- Rollback covers settings that stop the collector. It does not notice a wrong data endpoint. After a rollout, check that data from the cluster still arrives, and offer **Restore** if not.
- Roll out to one collector first, then to the rest of the cluster.
- Write every change to the audit log once that part of Phase 3 exists.

## Steps

Each step is one pull request with its tests.

| Step | Work | Done when |
|---|---|---|
| 0 | Try it by hand: supervisor, standard collector, a small OpAMP server | Settings arrive, a broken version rolls back, and the reported settings contain no secret value |
| 1 | Tables, cluster token, new endpoint, state of collectors | A collector with a wrong token is refused; two clusters show the right state |
| 2 | Clusters tab and install command (Docker first, then Helm) | A new cluster connects using only the command from the UI |
| 3 | Prometheus source, with a Kubernetes Secret or mounted file | A target that needs a token is scraped, and its metric appears in SigNoz |
| 4 | Versions, preview, restore, staged rollout | A bad version returns by itself, and Restore works |
| 5 | Secrets typed in the UI | No value in the database, API, logs or reported settings in plain text |
| 6 | Data keys and limits, using the existing ingestion-key API | A revoked key is refused, and a key over its limit stops |
| 7 | More sources, then the Target Allocator for many targets | |

Steps 0 to 3 are the first useful version.

Step 6 needs a small gateway of our own in front of the central collector. The standard collector can check a token, but has no limit for each key.

## Tests

- **Unit:** YAML for each login type, refused fields, token check, encryption, secret values removed from reported settings.
- **Integration (GitHub Actions):** two clusters in Docker, a Prometheus target that needs a token, a broken version, a replaced token. Run on SQLite and PostgreSQL.
- **Benchmark:** the server with 500 simulated collectors.

## Open questions

1. Do the clusters run Kubernetes, Docker, or both? This decides the first install command.
2. How many clusters and collectors are expected? One SigNoz server holds the connections in memory, so several servers need extra work.
3. ~~Which secrets come first: existing Kubernetes Secrets (planned) or values typed in the UI?~~ **Decided:** UI-typed AES-256-GCM encrypted secrets come first (with `k<id>:` key numbering for rotation), alongside Kubernetes Secret file references.
