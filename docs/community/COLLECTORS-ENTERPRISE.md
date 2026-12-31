# Collector control: enterprise level

What is needed before a company can trust this with production, and how to prove each part. It builds on [COLLECTORS.md](COLLECTORS.md) (server) and [COLLECTORS-UI.md](COLLECTORS-UI.md) (controls and steps).

Everything here is our own MIT code. Never open or copy the `ee/` or `cmd/enterprise/` code of SigNoz.

## Targets

These are goals to test, not results.

| Area | Target |
|---|---|
| SigNoz is down | Collectors keep collecting and sending with their last settings |
| The destination is down for 1 hour | No data lost, if the disk queue has the planned size |
| One SigNoz server fails | Collectors reconnect to another within 1 minute |
| A bad change | Reaches one collector, and is undone within 5 minutes |
| Size | 100 clusters and 2,000 collectors |
| Time from Apply to running | Under 1 minute for one cluster |
| Secret values | Never readable in the API, database, logs, versions or exports |
| Every change | Shows who, when, what and the result |

## 1. Reliability

**Collectors do not depend on SigNoz.** The supervisor stores its last settings on disk and uses them when SigNoz cannot be reached. The disk must survive a restart, so the Helm command needs a persistent volume.

**No lost data.**

- `file_storage` with `sending_queue` on every exporter, so the queue survives a restart.
- The form calculates the disk size: data per second × the longest stop to survive. For example, 2 MB/s for 1 hour needs 7.2 GB.
- `filelog` stores its position in the same place, so logs are not lost or repeated after a restart.
- An alert when the queue is 80% full.

**More than one of everything.**

| Part | How |
|---|---|
| SigNoz server | Several servers with PostgreSQL. SQLite allows only one |
| Gateway in a cluster | Two or more. Prometheus targets must be split between them, or data is doubled: use the Target Allocator |
| Agent | One on each node. A failed node loses only its own data |
| Central collector | Several behind a load balancer |

Today `trackConnection` keeps connections in the memory of one server. With several servers, a change made on one must reach collectors connected to another: save the version in the database, let every server check for new versions every few seconds, and send only to its own connections.

## 2. Access

Roles for each cluster or group, not only for all of SigNoz:

| Role | Can |
|---|---|
| Viewer | See state and data |
| Operator | Pause, restart, restore an earlier version |
| Editor | Change sources, labels and processing |
| Approver | Accept changes of others |
| Owner | Everything, including tokens and secrets |

Example: the payments team is Editor for `payments-*` clusters and sees nothing else.

Use one table: `user or team`, `role`, `cluster or group`. Check it in the server on every request, not only in the UI. This does not need OpenFGA, which is deferred in [DEFERRED.md](DEFERRED.md).

This controls who manages collectors. It does not hide the data of a cluster from other users of the explorers; that is a separate and larger item.

Login uses what exists: OIDC, SAML and TOTP. Service accounts with their own role are for automation.

## 3. Safe changes

| Control | Meaning |
|---|---|
| Approval | Clusters marked **protected** need a second person. Nobody approves their own change |
| Stages | One collector → one cluster → the group. Each stage waits for good results |
| Automatic undo | On refusal, error, disconnection or a drop in data |
| Change windows | Protected clusters change only at allowed times |
| Emergency change | An Owner can skip approval. It needs a reason and sends a notification |
| Lock | Stops all changes to a cluster, for example during an incident |
| Drift | Shows a collector whose settings differ from the approved version, and can correct it |

## 4. Audit

Record every change, approval, restore, token and secret action, failed login of a collector, and export:

`time, user or service, address, action, object, cluster, before, after, result`

- Never record secret values, only that they changed.
- Records can be added but not edited or deleted from the API.
- Keep them for a chosen time, 1 year by default, and allow export as JSON.
- Use the audit log of Phase 3. Its events, server and page exist; the part that stores them is missing, so it comes before this step.

## 5. Security

| Item | Now | Needed |
|---|---|---|
| Token of a cluster | One token for all collectors, stored as a hash | Expiry, overlap during replacement, last use, allowed addresses |
| Identity of a collector | Trusted if the token is right | Client certificates (mTLS) as an option |
| Encryption key of secrets | One key from an environment variable | Key number in the stored value, so a new key can replace the old one without entering secrets again. Later, a key service such as OpenBao |
| Traffic | Depends on the installation | TLS only. Refuse `http://` for protected clusters |
| Network access of sources | Any address | Allowed and refused address ranges for each cluster. Always refuse cloud metadata, `169.254.169.254` |
| Rate of failed logins | No limit | Limit for each address, and an alert |
| Permissions in Kubernetes | | The smallest role: read pods and nodes only. No write access |
| Images | Built by our workflow | Fixed versions, a list of contents (SBOM), signatures and a scan for known problems |

The network check on the server is a first step only, because a name can point to a different address inside the cluster. Give a Kubernetes NetworkPolicy with the Helm command for real enforcement.

## 6. Cost and limits

- Data per cluster, source and signal: per second, per day, and its share of the total.
- A daily limit for each cluster: warn at 80%, then either only warn, sample, or stop. Never stop by default.
- A list of the metrics with the most series, with **Drop this metric**.
- An estimate before applying a rule: "this removes about 40% of the logs", calculated from the last hour of stored data.

## 7. Everything as code

- The full API is documented in OpenAPI, as the rest of SigNoz.
- Export and import as YAML, without secret values.
- **Git mode** for a group: Git is the source of truth and the UI is read only. A command, `apply -f`, runs in the company's own CI and shows the difference first.
- A Terraform provider later, on the same API.

## 8. Operations

- **Health page** for the control system itself: connected collectors, changes waiting, failed versions, delay of each server.
- **Support file** for a cluster: versions, settings and errors, without secrets.
- **Ready alerts:** see COLLECTORS-UI.md, plus queue size, limits, tokens and certificates that expire in 14 days.
- **Backup:** the database and the encryption key, stored apart. Secrets cannot be read without the key. Test a restore for every release.
- **Upgrades:** SigNoz supports collectors of the current and previous two versions, and shows which clusters must update.
- **Guides:** lost collector, full queue, replaced key, leaked token, restore from a backup.

## Order

| Stage | Contents | Ready for |
|---|---|---|
| **A. Works** | Steps 1 to 8 of COLLECTORS-UI.md | Test clusters |
| **B. Safe** | Disk queue, stages and automatic undo, token expiry and overlap, address limits, key number, audit log | A company with one team |
| **C. Company** | Roles for each cluster, approval, protected clusters, several servers, limits and cost | Several teams |
| **D. Large** | Target Allocator, Git mode, mTLS, signatures, Terraform, tests at full size | Many clusters |

Do two things already in stage A, because changing them later is hard: the key number in stored secrets, and version records with user and result.

Stage D is not needed to start. Build a part when there is a user for it.

## Proof

Each target needs a test in GitHub Actions. The workflow `community-bench` can hold the size test.

| Test | Passes when |
|---|---|
| Stop SigNoz for 10 minutes | Data of those 10 minutes is complete |
| Stop the destination for 1 hour | Sent and stored counts are equal |
| Kill a collector while it sends | No lost logs. A few repeated ones are allowed |
| Send settings that break the collector | Only one collector is affected, and it recovers alone |
| Stop one of two SigNoz servers | All collectors return within 1 minute |
| Connect 2,000 simulated collectors | Apply reaches all, and server memory stays under a fixed limit |
| Try every API as every role | Only allowed actions work, also for clusters of other teams |
| Search for test secrets in the database, logs and exports | Nothing found |
| Restore a backup in an empty installation | Collectors connect and sources work |

Before stage C, ask someone outside the project for a security review. Our own tests do not replace it.
