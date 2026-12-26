# Install and upgrade

The image is `ghcr.io/taha2samy-3/community-plus`, for amd64 and arm64. Tags are the versions on the [releases page](https://github.com/taha2samy-3/signoz/releases), and `latest`.

## New installation

You need Docker with Compose 2.23.1 or later, and about 4 GB of free memory.

```bash
mkdir community-plus && cd community-plus
curl -fsSLO https://github.com/taha2samy-3/signoz/releases/latest/download/compose.yaml
docker compose up -d
```

1. Open <http://localhost:8080> and create the first account. It is the administrator.
2. Send OpenTelemetry data to port `4317` (gRPC) or `4318` (HTTP). The collector accepts data after the first account exists.

Settings go into a file named `.env` next to `compose.yaml`:

| Variable | Default | Meaning |
|---|---|---|
| `EXTERNAL_URL` | `http://localhost:8080` | The address that people open. Used in links and for single sign-on |
| `PORT` | `8080` | Port of the web interface |
| `VERSION` | the release of the file | Image tag |

Before you open the server to a network, put a reverse proxy with HTTPS in front of port 8080, and limit who can reach ports 4317 and 4318: the collector has no login.

## Switch from SigNoz

An existing installation of SigNoz `v0.157.2` or older only needs another image for its server. The data stays where it is.

1. Back up the database of the server: `/var/lib/signoz/signoz.db`, or the PostgreSQL database.
2. In your Compose file or Helm values, replace `signoz/signoz:<version>` or `signoz/signoz-community:<version>` with `ghcr.io/taha2samy-3/community-plus:<version>`.
3. Start the server again.

Features that need a SigNoz licence stop working. To go back, restore the backup: an older or original server may not start with a database that a newer one has changed.

## Upgrade

1. Read the release notes and back up the database, as above.
2. Download the new `compose.yaml`, or change the image tag.
3. Run `docker compose up -d`.

## Remove

`docker compose down` keeps the data. `docker compose down -v` deletes it.
