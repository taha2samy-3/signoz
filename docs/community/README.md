# Community fork

This is an unofficial fork of [SigNoz](https://github.com/SigNoz/signoz). It is not affiliated with or supported by SigNoz Inc. It adds features to the MIT-licensed Community Edition, starting with login through OpenID Connect and SAML.

- [Install and upgrade](install.md): one Compose file for a new installation, or a new image for an existing one
- [Login with OpenID Connect](oidc.md): setup for Keycloak, Authentik and Microsoft Entra ID
- [Login with SAML 2.0](saml.md): setup for Keycloak, Microsoft Entra ID, Okta and Authentik
- [Two-factor codes](totp.md): a second step for password login
- [Roadmap](ROADMAP.md): what is planned, in which order, and why
- [Phases 2](Phases%202/README.md): Phase 2 working notes and [decision log](Phases%202/DECISIONS.md)
- [Deferred](DEFERRED.md): features postponed for now (OpenFGA custom roles, public dashboards)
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
| `community-release` | version tags, and pull requests that change the installation | Builds the server for amd64 and arm64 and tests it as a complete stack. For a tag, publishes the image and a GitHub release |
| `community-integration` | every pull request | Python integration tests of login and a few other suites, against a server built from `cmd/community` |
| `community-bench` | every push and pull request that changes code | Compares performance with a baseline, and reports it as a comment with flame graphs |

The upstream workflows were removed: they need the private `signoz/primus` repository, or SigNoz credentials for Docker Hub, GoReleaser Pro and Sentry.

The Python integration tests in `tests/integration` build their image from `cmd/community/Dockerfile.integration`. CI runs a part of them with SQLite; the suites are listed in the matrix of `community-integration.yaml`. The workflow leaves out tests that activate a license or create custom roles, because this fork has none of these. Before adding a suite to the matrix, check that it does not call `add_license`.

## Updating to a new upstream release

```bash
git fetch --no-tags upstream refs/tags/vX.Y.Z:refs/tags/vX.Y.Z
git checkout -b sync-vX.Y.Z community-plus
git merge vX.Y.Z
git rm -rq --ignore-unmatch ee cmd/enterprise   # deleted here, changed upstream
```

Also delete any upstream workflow that comes back under `.github/workflows`, set `UPSTREAM_BASE` in both `community-*.yaml` workflows to the commit of the new tag, and open a pull request into `community-plus`.

Database migrations of this fork are numbered from `9001`. The number identifies a migration: with a number that upstream also uses, one of the two would never run.

Do not push upstream `v*` tags to this repository.

## Publishing a release

Versions are named after the upstream version they are based on: `v0.157.2-plus.1`, `v0.157.2-plus.2`, and so on.

1. Add `docs/community/releases/<version>.md` with the release notes, and merge it.
2. Wait until `community-ci` has passed on `community-plus`.
3. Push the tag: `git tag <version> origin/community-plus && git push origin <version>`.
