# Nanit Recorder

Nanit Recorder is a self-hosted web application that mirrors a Nanit camera's
local RTMP feed, records it continuously, and provides a private browser-based
archive. It combines the original Nanit authentication and RTMP relay with a
recording service, PostgreSQL catalog, responsive web UI, clip exports,
favorites, and automatic retention. This application is a fork of indiefan/home_assistant_nanit

The complete deployment runs as two containers:

- `app`: Nanit client, RTMP relay, recorder, API, and web interface.
- `db`: PostgreSQL metadata catalog for cameras, recordings, favorites, clips,
  and settings.

## Features

### Live feed

- View the current camera feed from a desktop or mobile browser.
- HLS playback with automatic recovery and live-edge catch-up.
- Continue exposing the mirrored RTMP feed for Home Assistant, Homebridge, VLC,
  or other compatible clients.
- Graceful camera stream release and automatic reconnect after container
  updates or temporary connection failures.

Live browser playback normally trails the camera by approximately 8–12 seconds
because complete HLS segments must be recorded before the browser can play
them. The RTMP output used by Home Assistant has lower latency.

### Recordings

- Record continuously while the camera is online.
- Store video segments locally under `/data/recordings`.
- Browse recording days in reverse chronological order.
- Play a complete day using a scrubber labeled with the original time of day.
- Enter clip mode directly in the player and select precise start and end points
  with dual handles on the same playback bar.
- Mark recording days as favorites so automatic retention never removes them.

### Clips

- Create a named clip from any recorded time range.
- Use quick 30-second, 1-minute, and 5-minute selections.
- Export clips without re-encoding when the source permits it.
- Watch completed clips directly in the web application.
- Download completed clips through the dashboard.
- Store exported clips separately under `/data/clips`.

### Settings and security

- Dedicated settings interface for retention period, automatic cleanup, and
  archive time zone.
- Form-based login using signed, HttpOnly session cookies.
- CSRF protection for settings, favorites, clip creation, and deletion.
- Restrictive Content Security Policy and additional browser security headers.
- PostgreSQL is available only on the private Compose network.
- Container health checks and bounded Docker log rotation.

### Existing integrations

- Nanit email-based 2FA and renewable session support.
- Built-in RTMP server.
- Optional MQTT sensor and control integration.
- Optional Nanit event polling.

## Requirements

- A Nanit account with access to the camera.
- Docker Engine with Docker Compose.
- A server reachable from the camera over the local network.
- TCP port `1935` available for the camera's RTMP connection.
- A configurable TCP port for the web interface; the default is `18473`.

`NANIT_RTMP_ADDR` must be the LAN address of the Docker server, not the camera
address, a container address, `localhost`, or `127.0.0.1`.

Example:

```text
Camera:            192.168.0.90
Docker server:     192.168.0.50
NANIT_RTMP_ADDR:   192.168.0.50:1935
Dashboard:         http://192.168.0.50:18473
```

The camera and Docker server must be able to communicate. Guest Wi-Fi, AP
isolation, or separate IoT VLANs may block the connection even when both devices
have addresses on the same network.

## Quick start with Docker Compose

Clone the repository:

```bash
git clone https://github.com/jhoelbadilla/nanit-recorder.git
cd nanit-recorder
```

Create the local configuration and data directory:

```bash
cp .env.sample .env
mkdir -p data
```

Edit `.env` and set at least:

```dotenv
NANIT_RTMP_ADDR=192.168.0.50:1935
POSTGRES_PASSWORD=replace-with-a-long-random-password
APP_USERNAME=admin
APP_PASSWORD=replace-with-another-long-random-password
APP_TIME_ZONE=America/Toronto
WEB_PORT=18473
```

Generate strong passwords with:

```bash
openssl rand -base64 32
```

Build the application image using the standard Docker builder:

```bash
docker build -t home-assistant-nanit:local .
```

Generate the Nanit session with the interactive 2FA utility:

```bash
docker compose run --rm --no-deps \
  --entrypoint /app/scripts/init-nanit.sh app
```

The utility prompts for the Nanit email, password, and emailed 2FA code. It
writes `/data/session.json` into the persistent `./data` directory. The main
application can then renew the session without storing the Nanit password in
Compose.

Start the stack:

```bash
docker compose up -d
docker compose ps
docker compose logs -f app
```

Open:

```text
http://<docker-server-ip>:18473
```

Sign in with `APP_USERNAME` and `APP_PASSWORD` from `.env`.

## Portainer deployment

Portainer requires the locally tagged application image to exist on the same
Docker endpoint where the stack will run. The custom recorder image is not the
old `indiefan/nanit` Docker Hub image.

On the Docker server:

```bash
sudo mkdir -p /opt/nanit-recorder
sudo git clone https://github.com/jhoelbadilla/nanit-recorder.git /opt/nanit-recorder
cd /opt/nanit-recorder
sudo docker build -t home-assistant-nanit:local .
```

Confirm the image is available:

```bash
sudo docker image inspect home-assistant-nanit:local
```

In Portainer, create a Git-based stack with:

```text
Repository:    https://github.com/jhoelbadilla/nanit-recorder.git
Reference:     main
Compose path:  compose.yaml
```

Add these stack environment variables:

```dotenv
NANIT_RTMP_ADDR=192.168.0.50:1935
POSTGRES_PASSWORD=replace-with-a-long-random-password
APP_USERNAME=admin
APP_PASSWORD=replace-with-another-long-random-password
APP_TIME_ZONE=America/Toronto
WEB_BIND_ADDRESS=0.0.0.0
WEB_PORT=18473
RTMP_BIND_ADDRESS=0.0.0.0
RECORDING_ENABLED=true
RECORDING_RETENTION_DAYS=30
RECORDING_SEGMENT_SECONDS=4
RECORDING_PURGE_ENABLED=true
NANIT_LOG_LEVEL=info
```

Deploy the stack. On the first deployment the app may restart until a valid
Nanit session is present. Find the app container and its exact `/data` mount:

```bash
APP_CONTAINER=$(docker ps -aq \
  --filter label=com.docker.compose.service=app \
  --filter label=com.docker.compose.project=nanit-archive | head -n 1)

DATA_PATH=$(docker inspect "$APP_CONTAINER" \
  --format '{{range .Mounts}}{{if eq .Destination "/data"}}{{.Source}}{{end}}{{end}}')
```

Stop the application, run the interactive 2FA utility against that same data
directory, and start it again:

```bash
docker stop "$APP_CONTAINER"

docker run --rm -it \
  -v "$DATA_PATH:/data" \
  --entrypoint /app/scripts/init-nanit.sh \
  home-assistant-nanit:local

docker start "$APP_CONTAINER"
```

Do not use `docker pull home-assistant-nanit:local`; it is a local image tag.
After code updates, pull the repository and rebuild the tag before redeploying
the Portainer stack.

### One-command updates

The repository includes [`scripts/update-deployment.sh`](scripts/update-deployment.sh),
which fetches and fast-forwards `main`, rebuilds the local application image,
triggers a Portainer redeployment, and waits for the replacement container to
become healthy.

Enable the stack webhook in Portainer under **Stacks → nanit-archive →
Webhooks**, then store the generated URL on the Docker server:

```bash
sudo install -m 600 /dev/null /etc/nanit-recorder-portainer-webhook
sudo nano /etc/nanit-recorder-portainer-webhook
```

Paste only the Portainer webhook URL into that file. Treat the URL as a secret:
anyone who has it can trigger a stack redeployment.

Run future updates with:

```bash
cd /opt/nanit-recorder
sudo ./scripts/update-deployment.sh
```

The updater refuses non-fast-forward Git changes, dirty tracked files, an
unexpected branch, Docker build failures, and containers that do not use the
new image. Run `./scripts/update-deployment.sh --help` for optional settings and
direct Docker Compose mode.

## Configuration

| Variable | Default | Purpose |
|---|---:|---|
| `NANIT_RTMP_ADDR` | required | Docker host LAN address and RTMP port visible to the camera. |
| `APP_USERNAME` | required | Dashboard login username. |
| `APP_PASSWORD` | required | Dashboard login password and session-signing secret. |
| `POSTGRES_PASSWORD` | required | Password shared by the app and PostgreSQL service. |
| `WEB_PORT` | `18473` | Web dashboard port published on the Docker host. |
| `WEB_BIND_ADDRESS` | `0.0.0.0` | Host address used for the web port binding. |
| `RTMP_BIND_ADDRESS` | `0.0.0.0` | Host address used for the RTMP port binding. |
| `APP_TIME_ZONE` | `UTC` | IANA time zone used to group recordings into local days. |
| `RECORDING_ENABLED` | `true` | Enables continuous recording. |
| `RECORDING_RETENTION_DAYS` | `30` | Number of days to retain non-favorite recordings. |
| `RECORDING_SEGMENT_SECONDS` | `4` | Requested HLS segment duration. |
| `RECORDING_PURGE_ENABLED` | `true` | Enables automatic deletion of expired, non-favorite days. |
| `NANIT_LOG_LEVEL` | `info` | One of `trace`, `debug`, `info`, `warn`, `error`, `fatal`, or `panic`. |

See [`.env.sample`](.env.sample) for MQTT and event-polling options.

Changing `POSTGRES_PASSWORD` after PostgreSQL has initialized does not change
the password stored inside the existing database volume. Keep this value stable
or deliberately migrate the database credentials.

## Storage

The application bind-mounts `./data` at `/data`:

```text
data/
├── session.json       Nanit authentication session
├── recordings/        Recorded HLS video segments
├── clips/             Exported named clips
├── live/              Disposable live data
└── log/               Application data reserved for logs
```

PostgreSQL data is stored in the `postgres-data` named Docker volume. Back up
the bind-mounted data and PostgreSQL volume together so video files and catalog
metadata remain consistent.

The Nanit session file grants access to the associated Nanit account. Treat it
like a password, keep it off Git, and restrict access to the Docker server.

## Home Assistant

Find the `baby_uid` in the app logs after the camera connects:

```bash
docker compose logs app | grep baby_uid
```

Then add the RTMP source to Home Assistant:

```yaml
camera:
  - name: Nanit
    platform: ffmpeg
    input: rtmp://192.168.0.50:1935/local/YOUR_BABY_UID
```

The RTMP address uses the Docker server IP. The camera IP is not used in this
URL.

## Operations

```bash
# Service state
docker compose ps

# Follow application and database logs
docker compose logs -f app db

# Restart only the application
docker compose restart app

# Stop the stack while preserving data
docker compose down

# Update and rebuild
git pull origin main
docker build -t home-assistant-nanit:local .
docker compose up -d --force-recreate app
```

Do not run `docker compose down --volumes` unless deleting the PostgreSQL
catalog, favorites, settings, and clip metadata is intentional.

## Troubleshooting

### `No such image: home-assistant-nanit:local`

Build the image on the same Docker endpoint used by Compose or Portainer:

```bash
docker build -t home-assistant-nanit:local .
```

### `No stream publisher registered yet`

The recorder is ready, but the camera has not connected to the RTMP server.
Check that:

- The camera is powered on and not in sleep mode.
- `NANIT_RTMP_ADDR` contains the Docker server IP.
- TCP port `1935` is reachable from the camera network.
- Guest Wi-Fi, client isolation, or VLAN rules are not blocking the camera.

### `Too many app connections`

Nanit limits concurrent mobile streaming sessions. Close active Nanit live
views and allow the application to retry. The recorder retries automatically.

### Database password authentication failure

The database volume was probably initialized with a different password. Restore
the original `POSTGRES_PASSWORD`. Do not delete an existing database volume if
it contains recording metadata you need.

### Live video latency

Approximately 8–12 seconds is expected for browser HLS playback. Latency should
remain bounded rather than continuously increasing. The RTMP output is the
better choice for low-latency local integrations.

## Architecture and additional documentation

- [Docker Compose operations](docs/docker-compose.md)
- [Web application architecture](docs/web-application-architecture.md)
- [Developer notes](docs/developer-notes.md)
- [Home Assistant example](docs/home-assistant.md)

## Project history

This project builds on the reverse-engineering and RTMP relay work from
`indiefan/home_assistant_nanit`, which itself continued the original Nanit
project by Adam Staněk. It now focuses on a complete self-hosted recording and
archive experience while retaining compatibility with the original local RTMP
and MQTT integrations.
