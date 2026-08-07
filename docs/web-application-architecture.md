# Standalone Nanit archive: architecture and implementation plan

## Decision summary

Keep the existing Go Nanit client and RTMP relay, and evolve it into a modular Go
monolith. The same Go HTTP server exposes the JSON API, HLS manifests and
segments, and an embedded browser dashboard. PostgreSQL runs in the only separate
container.

Next.js is not recommended for this project. It would put a second long-running
application process in the app container even though the Go process already owns
the live, in-memory RTMP stream. The embedded dashboard provides the required
interactive player and timeline without a Node production runtime or an internal
Go/Node API boundary.

The checked-in `compose.yaml` is the deployment foundation: it runs the current
relay/status server and a private PostgreSQL service. Recording, archive APIs, and
the new UI are implementation work described below; the Compose environment and
data directories are intentionally ready for those phases.

## Target topology

```mermaid
flowchart LR
    C[Nanit camera] -->|push RTMP :1935| A
    B[Browser] -->|HTTP :18473 externally| A

    subgraph AC[app container]
        A[Go application]
        A --> R[Recorder manager]
        R -->|one ffmpeg per active camera| F[FFmpeg]
        A --> W[API + embedded React UI]
        F --> L[/data/live]
        F --> H[/data/recordings]
        A --> P[/data/clips]
    end

    A <-->|metadata and jobs| D[(PostgreSQL container)]
    W -->|HLS playlists and media| B
```

There is one public web origin and one application process. FFmpeg is a managed
child process used as a media tool, not another server. RTMP is published only so
the camera and existing Home Assistant clients can reach it. PostgreSQL and its
port are private to the Compose network.

## Component boundaries

### Nanit gateway

Retain the existing authentication, websocket, RTMP listener, MQTT integration,
and stream health state. Refactor the RTMP handler so publisher lifecycle events
can start and stop a recorder. Subscriber writes must be bounded and non-blocking;
a slow Home Assistant or FFmpeg subscriber must never stall camera ingestion.

### Recorder manager

Run exactly one FFmpeg recorder for each active camera stream. FFmpeg subscribes
to `rtmp://127.0.0.1:1935/local/<baby_uid>`, copies H.264/AAC without transcoding,
and writes short HLS MPEG-TS segments with program date/time. Four-second segments
are a useful initial default: low enough live latency and clip granularity without
creating an extreme file count.

The manager owns child-process cancellation, exponential restart backoff, stale
playlist recovery, disk-space checks, and reconciliation after an unclean restart.
It indexes a segment only after FFmpeg has atomically closed it. A recording
session ends whenever the source disconnects; reconnecting creates a new session
and the historical manifest inserts an HLS discontinuity.

### HTTP application

Use one router and origin for:

- the embedded React/Vite application;
- REST/JSON endpoints under `/api/v1`;
- generated live and historical HLS playlists;
- authenticated media delivery with byte-range support;
- clip creation and download; and
- readiness, liveness, and storage diagnostics.

Do not expose `/data` as a general static directory. Resolve media by database ID,
clean all generated names, and verify every resolved path remains under the
configured recording or clip root.

### React application

Use `hls.js` with native HLS fallback. The historical page is calendar-first: a
day picker, a full-local-day timeline with recorded ranges and gaps, a player, and
in/out clip markers. The slider represents wall-clock time in the camera's
configured timezone rather than compressed video duration. Most days are 24
hours; daylight-saving transitions must correctly render 23 or 25 hours and
disambiguate a repeated hour. Selecting a gap moves to the next available range
and clearly labels the missing interval.

The library page lists saved clips and recording days. A favorite toggle belongs
to a recording day, which is the user-visible historical "video" and the unit of
retention. Clips are stored separately and are never removed by recording
retention; they can be deleted only through an explicit clip action.

## Storage layout

```text
/data/
  session.json                         # Nanit refresh token; sensitive
  live/<camera_uid>/                    # rolling manifests; disposable
  recordings/<camera_uid>/YYYY/MM/DD/
    <session_uuid>/seg_<sequence>.ts   # immutable closed segments
  clips/<camera_uid>/YYYY/MM/
    <clip_uuid>-<safe-name>.mp4
  log/
```

Only `/data/live` is disposable on restart. Recording and clip paths are generated
from server-owned UUIDs; the display name is metadata and only a sanitized slug is
used in a downloadable filename.

PostgreSQL stores metadata, not video bytes. Suggested initial schema:

| Table | Important fields | Purpose |
| --- | --- | --- |
| `cameras` | `id`, `baby_uid`, `name`, `timezone` | Camera identity and day boundary |
| `recording_days` | `camera_id`, `local_date`, `favorite`, `purge_state`, timestamps | Calendar/favorite/retention unit |
| `recording_sessions` | `day_id`, start/end UTC, status, codec details | Continuous source connection |
| `media_segments` | `session_id`, start UTC, duration, sequence, relative path, bytes | Timeline and HLS generation |
| `clips` | camera/day IDs, name, start/end UTC, path, status, error, bytes | Asynchronous saved clip job |
| `app_settings` | purge enabled, retention days, timezone, clip mode | Runtime configuration |
| `purge_runs` | cutoff, status, counts, bytes, error | Auditable cleanup history |

Use UTC timestamps in the database and filesystem metadata. Convert to the
camera's IANA timezone only for grouping and display. Enforce unique constraints
on `baby_uid`, `(camera_id, local_date)`, segment relative path, and clip path.

## API surface

The first stable API can be small:

| Method and path | Behavior |
| --- | --- |
| `GET /api/v1/cameras` | Camera names and live/recording health |
| `GET /api/v1/cameras/{id}/live.m3u8` | Short rolling live playlist |
| `GET /api/v1/cameras/{id}/days?from=&to=` | Days, duration, favorite, and size |
| `GET /api/v1/cameras/{id}/days/{date}/timeline` | Recorded UTC spans mapped to local day |
| `GET /api/v1/cameras/{id}/days/{date}/index.m3u8` | Historical playlist with discontinuities |
| `PATCH /api/v1/cameras/{id}/days/{date}` | Set or clear favorite |
| `POST /api/v1/clips` | Queue named clip with camera ID and UTC in/out times |
| `GET /api/v1/clips` | List clips and job status |
| `GET /api/v1/clips/{id}/download` | Stream/download completed MP4 |
| `DELETE /api/v1/clips/{id}` | Explicitly delete one clip and its file |
| `GET/PATCH /api/v1/settings` | Read/update validated retention and timezone settings |
| `GET /api/v1/system/storage` | Free bytes, indexed bytes, and recorder state |

Clip creation returns `202 Accepted`. A bounded in-process worker claims queued
jobs from PostgreSQL with `FOR UPDATE SKIP LOCKED`, runs FFmpeg, writes to a
temporary filename, then atomically renames it and marks the job complete. Retried
requests use an idempotency key. Exact cuts require transcoding at the boundaries;
offer `accurate` and `fast/keyframe` modes because low-power hosts may prefer the
latter.

## Live and historical playback

The recorder writes one immutable segment set. The server generates two views:

- Live: the newest few segments with no `ENDLIST`, producing roughly 12-20 seconds
  of latency at the initial four-second segment size.
- Historical: all segments overlapping the selected local day, with
  `PROGRAM-DATE-TIME`, discontinuities for reconnects/gaps, and `ENDLIST` for a
  completed day.

The timeline endpoint is separate from HLS because a media player's duration
collapses gaps. The UI uses the endpoint to render the entire local calendar day,
then maps a selected wall-clock instant to the appropriate media position.

## Retention and favorites

Run the purge sweep on startup and hourly. A day is eligible only when all of the
following are true:

1. automatic purge is enabled;
2. its local date is older than the configured cutoff;
3. it is not the current recording day;
4. `favorite` is false; and
5. no recorder or clip job is currently reading it.

Lock and re-check the day row before deletion so a simultaneous favorite action
wins. Mark the row `purging`, delete only its validated recording directory, then
delete segment/session rows and mark the day purged in one final transaction.
The sweep is idempotent and retries partial work after a crash. Saved clips are
independent files, so purging their source day cannot break them.

Retention age and disk pressure solve different problems. Add a configurable
minimum-free-space guard: pause new recording and surface a prominent UI error if
space drops below it. Do not silently override favorites during low-space events.

## Security and operational constraints

- Treat `/data/session.json`, camera footage, clips, database backups, and logs as
  sensitive. The data bind mount should not be world-readable.
- Add application login before making the web port reachable outside a trusted
  LAN. Prefer an authenticated HTTPS reverse proxy for remote access; never expose
  RTMP or PostgreSQL to the public internet.
- Use same-site, HTTP-only cookies, CSRF protection for mutations, rate limits for
  login and clip creation, and redact Nanit/database secrets from logs.
- Validate clip duration and cap concurrent FFmpeg jobs to protect CPU and disk.
- Readiness means migrations completed, PostgreSQL reachable, and data roots
  writable. Camera offline status must not make the web app unready.
- Back up `/data` and PostgreSQL at the same logical point. Restore reconciliation
  should re-index closed segments that exist on disk but are absent from the DB.

## Implementation plan

### Phase 0 - deployment foundation (included in this change)

- Add the app/PostgreSQL Compose stack, health checks, persistent stores, logging
  limits, and environment contract.
- Make the existing HTTP status server configurable and pre-create the live,
  recordings, and clips roots.
- Modernize the runtime base image and Docker build context.

Acceptance: `docker compose config` validates; after 2FA initialization,
`docker compose up -d` starts a healthy database and the existing relay/status
page without changing the RTMP URL used by Home Assistant.

### Phase 1 - persistence and recorder

- Add PostgreSQL migrations and repositories for cameras, days, sessions, and
  segments.
- Publish RTMP connect/disconnect events and harden broadcaster backpressure.
- Implement the FFmpeg supervisor, segment writer/indexer, recovery scan, and
  recorder/storage health endpoints.
- Generate and test live HLS from the persisted segments.

Acceptance: a 12-hour soak survives camera reconnects and an app restart, creates
no corrupt indexed segments, keeps RTMP mirroring usable, and plays live video in
Safari plus an `hls.js` browser.

### Phase 2 - archive API and UI

- Add the camera/day/timeline/historical-manifest endpoints.
- Create the React shell, live player, calendar, availability bars, and full-day
  scrubber with timezone and daylight-saving tests.
- Add favorite mutations with optimistic UI and server reconciliation.

Acceptance: a user can choose a day, see gaps, jump to any recorded wall-clock
time, play across segment boundaries/reconnects, and favorite/unfavorite the day.

### Phase 3 - clips

- Add durable clip jobs, bounded worker execution, progress/error states, safe
  filenames, atomic output, download, rename, and explicit delete.
- Add in/out markers and saved-clips library UI.

Acceptance: a named clip spanning multiple segments/reconnect boundaries becomes
a playable MP4, survives source-day purge, and cannot escape `/data/clips` through
its supplied name.

### Phase 4 - retention and settings

- Implement settings validation, hourly purge sweeps, favorite locking, audit
  records, dry-run logging, and startup repair.
- Add retention/timezone/minimum-space controls and storage projections to the UI.

Acceptance: eligible old days are removed from disk and DB, favorite days and all
clips remain, failed deletions retry safely, and changing retention never deletes
the active day.

### Phase 5 - hardening and release

- Add login/session security, CSRF protection, rate limits, structured metrics,
  backup/restore documentation, multi-architecture image builds, and upgrade tests.
- Test corrupt playlists, DB downtime, disk-full behavior, clock/DST changes,
  abrupt power loss, and concurrent favorite/purge/clip operations.

Acceptance: unattended restart and recovery are safe, no public route exposes an
arbitrary file, secrets are absent from logs, and the documented restore produces
a consistent catalog and playable footage.

## Recommended implementation order inside the codebase

Introduce `internal/catalog`, `internal/recorder`, `internal/media`,
`internal/retention`, and `internal/httpapi` packages before adding UI code. Keep
Nanit protocol code in `pkg/client` and RTMP transport code in `pkg/rtmpserver`.
Generate SQL with explicit migrations rather than auto-migration, and define API
contracts before building the React screens. This order makes the recorder and
retention invariants testable without a browser and avoids coupling media safety
to UI behavior.
