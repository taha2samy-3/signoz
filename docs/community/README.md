# Community fork

This is an unofficial fork of [SigNoz](https://github.com/SigNoz/signoz). It is not affiliated with or supported by SigNoz Inc. It adds features to the MIT-licensed Community Edition, starting with generic OpenID Connect login.

- [Roadmap](ROADMAP.md): what is planned, in which order, and why
- [Benchmarks and flame graphs](benchmarks.md): how performance is measured

## Branches

| Branch | Purpose |
|---|---|
| `community-plus` | The fork. All work goes here. Based on upstream `v0.157.2`. |
| `main` | Copy of upstream `main`. Never commit to it. |
| `bench-results` | Pictures for the performance reports. Written by CI. |

## Licensing rules

Upstream licenses everything under `ee/` and `cmd/enterprise/` under the [SigNoz Enterprise License](https://github.com/SigNoz/signoz/blob/main/ee/LICENSE). Everything else is MIT.

1. `ee/` and `cmd/enterprise/` are removed from this branch and must not come back. The `license-guard` CI job enforces this.
2. Do not copy, translate or paraphrase enterprise code, including from the git history or from upstream. If you have read the enterprise implementation of a feature, do not write that feature here.
3. Build from the MIT-licensed code in this branch, public documentation and public specifications.
4. Keep the `LICENSE` file and its copyright notice.

## CI

| Workflow | Runs on | What it does |
|---|---|---|
| `community-ci` | every push and pull request | License guard, Go build, vet and tests, generated files, frontend types, lint, format and tests, Docker image build |
| `community-bench` | every push and pull request that changes code | Compares performance with a baseline, and reports it as a comment with flame graphs |

The upstream workflows were removed: they need the private `signoz/primus` repository, or SigNoz credentials for Docker Hub, GoReleaser Pro and Sentry.

The Python integration tests in `tests/integration` do not run in CI yet. They build their image from `cmd/enterprise`, which this branch does not have. Phase 1 of the roadmap fixes this.

## Updating to a new upstream release

```bash
git fetch --no-tags upstream refs/tags/vX.Y.Z:refs/tags/vX.Y.Z
git checkout -b sync-vX.Y.Z community-plus
git merge vX.Y.Z
git rm -rq --ignore-unmatch ee cmd/enterprise   # deleted here, changed upstream
```

Also delete any upstream workflow that comes back under `.github/workflows`, set `UPSTREAM_BASE` in both `community-*.yaml` workflows to the commit of the new tag, and open a pull request into `community-plus`.

Do not push upstream `v*` tags to this repository.
