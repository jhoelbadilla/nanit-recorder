#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
readonly SCRIPT_DIR
REPO_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
readonly REPO_DIR

DEPLOY_BRANCH="${DEPLOY_BRANCH:-main}"
IMAGE_NAME="${IMAGE_NAME:-home-assistant-nanit:local}"
COMPOSE_PROJECT="${COMPOSE_PROJECT:-nanit-archive}"
WEBHOOK_FILE="${PORTAINER_WEBHOOK_FILE:-/etc/nanit-recorder-portainer-webhook}"
HEALTH_TIMEOUT_SECONDS="${HEALTH_TIMEOUT_SECONDS:-180}"

log() {
  printf '[nanit-update] %s\n' "$*"
}

fail() {
  printf '[nanit-update] ERROR: %s\n' "$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Update a Nanit Recorder deployment from Git.

Usage:
  update-deployment.sh

Portainer mode (recommended):
  Set PORTAINER_WEBHOOK_URL or place only the stack webhook URL in:
  /etc/nanit-recorder-portainer-webhook

Docker Compose mode:
  Set DEPLOY_MODE=compose and keep the deployment .env in the repository root.

Optional environment variables:
  DEPLOY_BRANCH             Git branch to deploy (default: main)
  IMAGE_NAME                Local image tag (default: home-assistant-nanit:local)
  COMPOSE_PROJECT           Compose project label (default: nanit-archive)
  PORTAINER_WEBHOOK_FILE    Webhook file path
  HEALTH_TIMEOUT_SECONDS    Health-check timeout (default: 180)
EOF
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  usage
  exit 0
fi
[[ $# -eq 0 ]] || fail "unknown argument: $1 (use --help)"

for command_name in git docker; do
  command -v "$command_name" >/dev/null 2>&1 || fail "$command_name is required"
done

docker info >/dev/null 2>&1 || fail "cannot access Docker; run this script with sudo or grant this user Docker access"
git -C "$REPO_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1 || fail "$REPO_DIR is not a Git repository"

deploy_mode="${DEPLOY_MODE:-portainer}"
portainer_webhook="${PORTAINER_WEBHOOK_URL:-}"
if [[ "$deploy_mode" == "portainer" && -z "$portainer_webhook" && -f "$WEBHOOK_FILE" ]]; then
  IFS= read -r portainer_webhook < "$WEBHOOK_FILE" || true
fi
if [[ "$deploy_mode" == "portainer" ]]; then
  command -v curl >/dev/null 2>&1 || fail "curl is required for Portainer deployment"
  [[ "$portainer_webhook" == http://* || "$portainer_webhook" == https://* ]] || fail "configure PORTAINER_WEBHOOK_URL or $WEBHOOK_FILE with the Portainer stack webhook URL"
  [[ "$portainer_webhook" != *[[:space:]]* && "$portainer_webhook" != *\"* && "$portainer_webhook" != *\\* ]] || fail "the Portainer webhook URL contains invalid characters"
elif [[ "$deploy_mode" == "compose" ]]; then
  docker compose version >/dev/null 2>&1 || fail "the Docker Compose plugin is required for compose mode"
  [[ -f "$REPO_DIR/.env" ]] || fail "compose mode requires $REPO_DIR/.env"
else
  fail "DEPLOY_MODE must be portainer or compose"
fi

current_branch="$(git -C "$REPO_DIR" symbolic-ref --quiet --short HEAD)" || fail "the repository is in detached HEAD state"
[[ "$current_branch" == "$DEPLOY_BRANCH" ]] || fail "expected branch $DEPLOY_BRANCH, found $current_branch"

if ! git -C "$REPO_DIR" diff --quiet || ! git -C "$REPO_DIR" diff --cached --quiet; then
  fail "tracked files contain local changes; commit or restore them before deploying"
fi

log "Fetching origin/$DEPLOY_BRANCH"
git -C "$REPO_DIR" fetch --prune origin "$DEPLOY_BRANCH"
git -C "$REPO_DIR" merge --ff-only "origin/$DEPLOY_BRANCH"

local_revision="$(git -C "$REPO_DIR" rev-parse HEAD)"
remote_revision="$(git -C "$REPO_DIR" rev-parse "origin/$DEPLOY_BRANCH")"
[[ "$local_revision" == "$remote_revision" ]] || fail "local branch is ahead of origin/$DEPLOY_BRANCH; refusing to deploy unpublished commits"

old_container_id="$(docker ps -q \
  --filter "label=com.docker.compose.project=$COMPOSE_PROJECT" \
  --filter 'label=com.docker.compose.service=app' | head -n 1)"
old_image_id="$(docker image inspect "$IMAGE_NAME" --format '{{.Id}}' 2>/dev/null || true)"

log "Building $IMAGE_NAME at commit ${local_revision:0:12}"
docker build --tag "$IMAGE_NAME" "$REPO_DIR"
new_image_id="$(docker image inspect "$IMAGE_NAME" --format '{{.Id}}')"

if [[ "$new_image_id" == "$old_image_id" ]]; then
  log "Image contents are unchanged; redeploying to verify desired state"
else
  log "Built image $new_image_id"
fi

if [[ "$deploy_mode" == "portainer" ]]; then
  log "Triggering Portainer stack redeployment"
  printf 'url = "%s"\n' "$portainer_webhook" | \
    curl --fail --silent --show-error --request POST --output /dev/null --config -
else
  log "Recreating the Compose application service"
  docker compose --project-directory "$REPO_DIR" --file "$REPO_DIR/compose.yaml" up -d --force-recreate app
fi

log "Waiting for the replacement application container"
deadline=$((SECONDS + HEALTH_TIMEOUT_SECONDS))
new_container_id=""
container_status=""
while (( SECONDS < deadline )); do
  new_container_id="$(docker ps -q \
    --filter "label=com.docker.compose.project=$COMPOSE_PROJECT" \
    --filter 'label=com.docker.compose.service=app' | head -n 1)"
  if [[ -n "$new_container_id" && "$new_container_id" != "$old_container_id" ]]; then
    container_status="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$new_container_id")"
    if [[ "$container_status" == "healthy" || "$container_status" == "running" ]]; then
      running_image_id="$(docker inspect --format '{{.Image}}' "$new_container_id")"
      [[ "$running_image_id" == "$new_image_id" ]] || fail "replacement container is not using the newly built image"
      log "Deployment complete: container ${new_container_id:0:12} is $container_status"
      log "Deployed commit ${local_revision:0:12}"
      exit 0
    fi
  fi
  sleep 3
done

if [[ -n "$new_container_id" ]]; then
  docker logs --tail 40 "$new_container_id" >&2 || true
fi
fail "application did not become healthy within $HEALTH_TIMEOUT_SECONDS seconds (last status: ${container_status:-not running})"
