# Collector control: UI and full control

What a user can control in every collector, where it is in the UI, and in which order to build it. The server design is in [COLLECTORS.md](COLLECTORS.md). Reliability, access, approval and audit are in [COLLECTORS-ENTERPRISE.md](COLLECTORS-ENTERPRISE.md).

## Decision

**Collecting data has one place. Processing data stays next to its signal. Links connect the two.**

- **Collectors** bring data in: from which address, with which secret, in which cluster.
- **Pipelines** change data after it arrives: split a log into fields, rename or edit them.

Both run in a collector, but they answer different questions, often for different people.

| Place | Contains | Status |
|---|---|---|
| **Settings → Collectors** | Sources, Clusters, Secrets | In progress |
| **Logs → Pipelines** | Parsing and editing logs | Exists, stays where it is |
| **Metrics → Volume Control** | Reducing the volume of metrics | UI page exists; its Community backend (`pkg/modules/metricreductionrule`) returns an enterprise-only error |

Reasons:

- A cluster and a secret serve metrics, logs and traces. Splitting them by signal would repeat the same settings in each section.
- Someone who edits the shape of logs is already looking at logs.
- Moving Pipelines would change upstream files and make every sync with SigNoz harder.

## How others divide it

| Product | Managing collectors | Processing |
|---|---|---|
| Datadog | [Fleet Automation](https://docs.datadoghq.com/agent/fleet_automation/), a place of its own | Metrics are reduced [from the metrics catalog](https://docs.datadoghq.com/metrics/metrics-without-limits/). [Observability Pipelines](https://docs.datadoghq.com/observability_pipelines/) is a separate product |
| Grafana Cloud | [Connections → Fleet Management](https://grafana.com/docs/grafana-cloud/send-data/fleet-management/introduction/) | The collector's own pipelines are in the same place, in the Remote configuration tab |
| Elastic | [Fleet](https://www.elastic.co/docs/reference/fleet), a place of its own | [Ingest Pipelines](https://www.elastic.co/guide/en/fleet/8.19/data-streams-pipeline-tutorial.html), a separate page |

All three have one central place for collectors. Datadog and Elastic keep processing apart from it, which is closest to this plan.

## Fix first

These block full control. Checked in the code on 2027-01-01 and fixed in PR #18 (`feat/collectors-config-delivery`).

| # | Problem | Where | Fix |
|---|---|---|---|
| 1 | **Settings are never sent.** A source is saved and previewed, but no collector receives it | `opamp.go` does not offer remote settings, and nothing uses `collector_config_version` | Fixed: `OffersRemoteConfig`, `collector_config_version` store/apply/restore, and live WS/connect push |
| 2 | The generated YAML has only a receiver | `BuildPrometheusYAML` | Fixed: `BuildClusterCollectorYAML` adds `memory_limiter`, `resource/cluster` (`k8s.cluster.name`), `batch`, exporter (`otlphttp` or `nop`), and `service.pipelines.metrics` |
| 3 | Certificate files are not tracked as secrets. A secret typed in the UI never reaches the cluster for mTLS, and can be deleted while in use | `FetchClusterSecrets`, `ListSecrets`, `DeleteSecret` read only `secretName` | Fixed: `SourceSecretRefs` shared across `FetchClusterSecrets`, `ListSecrets`, and `DeleteSecret` |
| 4 | State mixes clusters: one source in two clusters gives one result | `GetSourceStatus` filters only by `job` | Fixed: optional `cluster` filter using `k8s.cluster.name`, targets keyed by `(cluster, instance)` |
| 5 | A `$` in a label can be read as a variable by the collector | Only `${` is refused | Fixed: `EscapeCollectorDollar` writes `$` as `$$` in rendered YAML |

Fixing 1 needs a merge test: several sources, one cluster, one valid file.

## Several clusters

Every cluster is controlled on its own: its token, sources, processing, labels, destination, versions, and Apply. Changing one does not touch the others.

To avoid entering the same thing many times:

- A source or rule can be used by several clusters.
- A cluster can **override** some fields of a shared source: targets, interval, secret, labels. The table shows which clusters have an override.
- **Groups** such as `production` hold several clusters. A source given to a group also reaches clusters added to it later.
- Apply works on one cluster or a group. For a group, it goes cluster by cluster and stops at the first failure.

Every explorer, dashboard and alert can then filter or compare by cluster.

## Labels

A label is added in the cluster, before data is sent, so it is on metrics, logs and traces alike.

| Level | Example | Applies to |
|---|---|---|
| Cluster, automatic | `k8s.cluster.name=production` | All data of the cluster. Cannot be removed |
| Group | `deployment.environment=production` | All clusters of the group |
| Cluster | `region=eu`, `team=platform` | All data of the cluster |
| Source | `service.name=payments` | Data of one source |
| From Kubernetes, automatic | `k8s.namespace.name`, `k8s.pod.name`, `k8s.node.name` | Each pod's data |
| Copied from Kubernetes | Pod label `app` becomes `service.name` | The user chooses which pod labels to copy |

If two levels set the same label, the more specific one wins: source, then cluster, then group. The automatic cluster label always wins.

Use the names above and not new ones. The infrastructure pages of SigNoz already use `k8s.cluster.name`, and the log details use `k8s.pod.name` to show a pod's metrics. A cluster without Kubernetes gets the same label, so that all clusters can be compared.

- The cluster name becomes a label value. Renaming a cluster splits old and new data, so warn before it.
- Warn when a label has many different values, such as a user ID or request ID. It makes metrics slow and large.
- Components: `resource` for fixed labels, `k8sattributes` for Kubernetes. The second needs permission to read pods, so add it to the Helm command.

In the UI, a cluster has a **Labels** tab with a table of name, value and level, and a preview of the labels a pod's data will have.

## Logs, and linking them to metrics and traces

### Collecting

| Source | Component | Notes |
|---|---|---|
| Logs of Kubernetes pods | `filelog` on `/var/log/pods` | Needs one collector on every node (DaemonSet) |
| Log files | `filelog` | Needs the folder mounted |
| System log | `journald` | |
| Kubernetes events | `k8sobjects` | One collector for each cluster, otherwise events repeat |
| From applications | `otlp` | |

Form for pod logs: namespaces to include and exclude, pod labels, format (automatic, JSON, plain, pattern), joining of multi-line errors, minimum level, start (new lines or all).

This needs two kinds of collector in a cluster: **agent**, one on each node for logs and host metrics, and **gateway**, for Prometheus and events. Each source type decides which kind it runs on, and each kind gets its own YAML. Otherwise every node would scrape the same Prometheus target.

### Linking

Two things link the data:

1. **The same labels.** With `k8s.cluster.name`, `k8s.namespace.name`, `k8s.pod.name` and `service.name` on all signals, a log opens the metrics of its pod and a metric opens the logs of its service.
2. **The trace ID.** With `trace_id` and `span_id` in a log, the log opens its trace and the trace shows its logs. The application must write the ID in its log. The form has a field for its name, such as `traceId`, and moves it to the right place.

| From | Link | Matches by |
|---|---|---|
| Log | Trace | `trace_id` |
| Log | Pod metrics | Cluster, namespace, pod |
| Metric | Logs | Cluster, `service.name`, time range |
| Trace | Logs | `trace_id` |

SigNoz already has some of these links. Check each one first with data from two clusters: the cluster must be part of the match, because two clusters can have pods or services with the same name.

A source shows **Linking**: which of the needed labels arrive, the share of logs with a trace ID, and what is missing.

## Levels of control

Most users need a form. Some need everything. Offer three levels, and always show the final YAML:

1. **Form:** the common fields of a source or cluster.
2. **Advanced section** in the same form: every option in the tables below.
3. **Extra YAML** for a cluster: added to the generated settings, for anything the forms do not cover.

Extra YAML may add components, but not change the generated ones, the cluster label, the connection to SigNoz or the secret folder. Refuse `${...}`, and accept only a list of allowed components. `filelog`, for example, can read any file the collector can read, so an administrator must turn it on for each cluster.

## What can be controlled

"Now" means the form has it today. "New" means it has to be built.

### Sources (Prometheus)

| Control | Setting | Status |
|---|---|---|
| Targets, path, HTTP or HTTPS, interval, timeout, labels | `static_configs`, `metrics_path`, `scheme`, ... | Now |
| Login: token, password, OAuth2, certificate | `*_file` fields | Now, see problem 3 |
| Pause and resume | `enabled` | Now |
| Find targets in Kubernetes | `kubernetes_sd_configs`: pod, service, endpoints, namespaces | New |
| Keep or drop targets | `relabel_configs` | New |
| Keep or drop metrics, remove labels | `metric_relabel_configs` | New |
| Protection from a target that is too large | `sample_limit`, `label_limit`, `body_size_limit` | New |
| Duplicate as a new source | | New |
| Test before saving | One collector tries the target, see Actions | New |

Later source types: host metrics, Kubernetes, PostgreSQL, MySQL, Redis, logs (see Logs), OTLP from applications. Each type has its own spec and YAML builder, so change `spec` from `PrometheusSourceSpec` to a value chosen by `kind` before adding the second one.

### Processing in the cluster

| Control | Component |
|---|---|
| Drop metrics, logs or spans by a condition | `filter` |
| Add, rename or remove attributes; hide personal data | `resource`, `attributes`, `transform` |
| Keep a share of traces | `probabilistic_sampler` |
| Keep errors and slow traces, and a share of the rest | `tail_sampling` |

Rules have an order that can be changed by dragging, and each rule can be paused.

`tail_sampling` needs all spans of a trace in one collector. Offer it only for clusters with one collector, until routing by trace ID exists.

### Destination

| Control | Setting |
|---|---|
| Endpoint, protocol (gRPC or HTTP), compression | `otlp`, `otlphttp` exporter |
| Data key and certificate | Secret file, as for sources |
| Different destination for metrics, logs or traces | One pipeline for each |
| Second destination, for example a backup | More than one exporter |
| Retries and queue | `retry_on_failure`, `sending_queue` |
| Keep unsent data on disk | `file_storage` extension |

### Collector resources

| Control | Setting |
|---|---|
| Memory limit | `memory_limiter`, always first in every pipeline |
| Batch size and delay | `batch` |
| Log level of the collector | `service.telemetry.logs.level` |

### Secrets

| Control | Status |
|---|---|
| Add, replace, delete; value never shown | Now |
| Refuse deletion while in use | Now, except certificates |
| Kubernetes Secret or typed value | Now |
| Last change and who made it | New |
| Reminder before an expiry date | New |
| Which clusters have fetched the new value | New |

### Actions

| Action | On | Notes |
|---|---|---|
| Apply | Cluster | Shows the difference first |
| Restore an earlier version | Cluster | Creates a new version, so history stays complete |
| Pause all sources | Cluster | Collectors stay connected |
| Restart | Collector or cluster | Only if the collector reports that it accepts the command |
| Test a target | Source and cluster | See below |
| Replace token | Cluster | Now. Keep the old token valid for a chosen time, so collectors can be updated without a gap |
| Remove a disconnected collector | Collector | |
| Copy settings to another cluster | Cluster | Secrets are referenced by name |
| Export and import as YAML | Everything | For Git and backups, without secret values |

**Test a target** needs work inside the cluster, because SigNoz cannot reach the address. Start with a simple version: apply the source to one collector, read `up` for 2 minutes, then continue or undo.

### What cannot be controlled from here

- **Updating the collector program.** The supervisor does not support it yet. Show the version and mark old ones; update with Helm or Docker.
- **Settings of the supervisor itself**, such as the SigNoz address. They are in the install command.
- **CPU and memory of the pod.** They belong to Helm or Docker.

## Settings → Collectors

| Tab | Contains |
|---|---|
| **Overview** | Clusters connected, sources failing, clusters with changes not applied, data per second |
| **Sources** | What is collected |
| **Processing** | Rules, with the clusters they apply to |
| **Clusters** | Clusters and groups, collectors, labels, destination, versions |
| **Secrets** | Names, types and use |

### Sources table

| Name | Type | Signal | Clusters | State | |
|---|---|---|---|---|---|
| payments | Prometheus | Metrics | production, staging | production 3/3, staging 0/1 | View data |
| pod logs | Kubernetes logs | Logs | production | Receiving, 62% with trace ID | View data |

- **Signal** comes from the type, so the user does not enter it.
- Filters: signal, type, cluster, state. Selecting rows allows pause, resume, change clusters and delete for several sources.
- **View data** opens the explorer of the signal, filtered to the source.

### One cluster

```
production    ● Connected   3 collectors   v12 applied
[ Apply changes (2) ]  [ Pause ]  [ Restart ]  [ ... ]

Collectors | Sources | Labels | Processing | Destination | Resources | Versions | YAML
```

- **Collectors:** version, state, last error, last contact, memory, data sent and refused.
- **Versions:** number, who, when, result, difference from the previous one, **Restore**.
- **YAML:** the final settings, read only, and the Extra YAML editor.

### Applying changes

Saving does not change a collector. Changes are collected, then applied together:

1. The user edits. The cluster shows **2 changes not applied**.
2. **Review** shows the difference in plain words and in YAML, with every error.
3. **Apply** sends the version to one collector.
4. After 2 minutes without a problem, it goes to the rest.
5. The result is **Applied**, or **Failed** with the reason, and the earlier version returns.

A problem means: the collector refused the settings, reported an error, disconnected, or its data stopped.

## Links between the pages

| From | Link | Opens |
|---|---|---|
| Metrics, also when empty | **Add source** | Sources, with the Prometheus form open |
| A metric's details | **Drop this metric** | Processing, with a rule filled in |
| Logs → Pipelines | **Where does this data come from?** | Sources, filtered to logs |
| Sources | **View data** | The explorer of the source's signal |

Keep the tab, filter and open form in the URL, for example `/settings/collectors?tab=sources&signal=metrics&add=prometheus`. Links and the browser's back button then work.

## Permissions

| Action | Viewer | Editor | Administrator |
|---|---|---|---|
| See clusters, sources and state | Yes | Yes | Yes |
| See final YAML | No | Yes | Yes |
| Change sources and processing | No | No | Yes |
| Clusters, tokens, secrets, Extra YAML | No | No | Yes |

A source makes a collector call an address inside the cluster, so it stays with administrators for now. Record who changed what in `created_by` of each version, and later in the audit log.

## Alerts

Offer these as ready alerts, off by default: collector disconnected for 5 minutes, target down, no data from a cluster, version failed, data refused by the destination.

They need the collector's own metrics (`otelcol_*`), so send them with the cluster label too.

## Steps

One pull request each, with tests.

| Step | Work | Done when |
|---|---|---|
| 1 | Problems 2, 3 and 5: one complete YAML for a cluster, all secrets tracked | The standard collector accepts the file (`otelcol-contrib validate`) for every login type, with several sources |
| 2 | Problem 1: send it, save versions, store the result | A source added in the UI is scraped in a real cluster without touching it |
| 3 | Problem 4: cluster and source labels, and the collector's own metrics | One source in two clusters shows two results, and all data can be filtered by cluster |
| 4 | Review, Apply, Versions, Restore | A broken version returns by itself in one cluster, and the other is not touched |
| 5 | Agent and gateway collectors, `spec` by type | Three nodes scrape a target once, not three times |
| 6 | Pod logs, with Kubernetes labels | Logs of two clusters arrive, each with the right cluster, namespace and pod |
| 7 | Linking: trace ID, links that include the cluster, the Linking state | The same pod name in two clusters opens the right metrics; a log opens its trace |
| 8 | URL state, Signal column, View data, Add source in Metrics and Logs | The example URL opens the form, and Back closes it |
| 9 | Groups, overrides, copied pod labels | A cluster added to a group gets its sources and labels |
| 10 | Destination and collector resources | Data survives a 10 minute stop of the destination |
| 11 | Advanced Prometheus: Kubernetes targets, keep and drop, limits | A dropped metric no longer arrives; a new pod is found |
| 12 | Processing rules | A rule removes an attribute before data leaves the cluster |
| 13 | Overview, bulk actions, pause, restart, token overlap | A token is replaced without a gap in the data |
| 14 | One collector first, then the rest; group rollout | A bad version reaches only one collector of one cluster |
| 15 | Alerts, export and import | An export imported in an empty SigNoz gives the same settings |
| 16 | Extra YAML | Generated parts and forbidden components are refused |
| 17 | More source types | One pull request for each |

**Do steps 1 and 2 before any new screen.** Until then the page shows settings that no collector uses. Steps 1 to 8 are a complete first version for several clusters, with metrics and linked logs.

## Tests

- **Unit:** YAML for every option, refused input, secrets used by each login type, difference between versions, permissions.
- **Integration (GitHub Actions):** real supervisors and collectors for two clusters, a target that needs a token, a broken version, a stopped destination, a replaced token, and pods with the same name in both clusters. SQLite and PostgreSQL.
- **UI (Jest):** every form, Review with errors, what each role sees.
- **Security:** no secret value in the API, database, logs, versions, export or reported settings.
