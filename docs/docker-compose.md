# Docker Compose

The repository-level [`compose.yaml`](../compose.yaml) starts two services:

- `app`: the Nanit RTMP relay and HTTP application, with persistent media under
  `./data` on the host.
- `db`: PostgreSQL metadata storage, persisted in the `postgres-data` named
  volume and available only on the private Compose network.

The application records HLS segments under `./data/recordings`, indexes them in
PostgreSQL, and stores exported clips under `./data/clips`. `APP_USERNAME` and
`APP_PASSWORD` are required and protect the dashboard, API, video manifests, and
media downloads. `/healthz` is intentionally unauthenticated for Docker health
checks only.

## First run

1. Create the local configuration and edit its required values:

   ```bash
   cp .env.sample .env
   mkdir -p data
   ```

   `NANIT_RTMP_ADDR` must be the Docker host's LAN address with port `1935`. It
   must be reachable by the camera and must not be `localhost` or the camera's
   own address.

2. Build the application image:

   ```bash
   docker compose build app
   ```

3. Create `/data/session.json` using Nanit's email-based 2FA flow:

   ```bash
   docker compose run --rm --no-deps \
     --entrypoint /app/scripts/init-nanit.sh app
   ```

4. Start the stack:

   ```bash
   docker compose up -d
   docker compose logs -f app
   ```

The dashboard is at `http://<docker-host>:8080` and will prompt for the configured
basic-auth credentials. The mirrored RTMP feed remains at
`rtmp://<docker-host>:1935/local/<baby_uid>`.

## Operations

```bash
docker compose ps
docker compose logs -f app db
docker compose restart app
docker compose down
```

`docker compose down` preserves both `./data` and the named PostgreSQL volume.
Do not add `--volumes` unless deleting all database metadata is intentional.

Back up both stores together: `./data` contains the sensitive Nanit session and
media files, while the PostgreSQL volume contains their catalog, favorites, clip
jobs, and settings. Keep the web port on a trusted LAN or behind an HTTPS reverse
proxy before remote access; Basic Auth protects the application but does not add
transport encryption.
