#!/usr/bin/env bash

set -Eeuo pipefail

ROOT="/opt/app/webcam"
SERVER_ENTRY="$ROOT/dist/server/server/index.js"
STAMP_FILE="$ROOT/.service-source-stamp"
POLL_SECONDS="${WEBCAM_POLL_SECONDS:-2}"
SERVER_PID=""

log() {
  printf '[webcam-manager] %s\n' "$*"
}

source_stamp() {
  local paths=(
    "$ROOT/src"
    "$ROOT/server"
    "$ROOT/public"
    "$ROOT/package.json"
    "$ROOT/package-lock.json"
    "$ROOT/angular.json"
    "$ROOT/tsconfig.json"
    "$ROOT/tsconfig.app.json"
    "$ROOT/tsconfig.server.json"
  )
  local existing=()
  local path

  for path in "${paths[@]}"; do
    if [[ -e "$path" ]]; then
      existing+=("$path")
    fi
  done

  if [[ "${#existing[@]}" -eq 0 ]]; then
    return 0
  fi

  find "${existing[@]}" -type f -printf '%T@ %p\n' 2>/dev/null | sort
}

write_stamp() {
  source_stamp >"$STAMP_FILE"
}

stamp_changed() {
  if [[ ! -f "$STAMP_FILE" ]]; then
    return 0
  fi

  local current_file
  current_file="$(mktemp)"
  source_stamp >"$current_file"

  if cmp -s "$STAMP_FILE" "$current_file"; then
    rm -f "$current_file"
    return 1
  fi

  mv "$current_file" "$STAMP_FILE"
  return 0
}

stop_server() {
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    log "stopping app pid=$SERVER_PID"
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi

  SERVER_PID=""
}

start_server() {
  log "starting app"
  (
    cd "$ROOT"
    exec node "$SERVER_ENTRY"
  ) &
  SERVER_PID="$!"
  log "app pid=$SERVER_PID"
}

build_app() {
  log "building app"
  (
    cd "$ROOT"
    npm run build
  )
}

restart_app() {
  stop_server
  start_server
}

cleanup() {
  stop_server
}

trap cleanup EXIT INT TERM

cd "$ROOT"

if build_app; then
  write_stamp
else
  log "initial build failed"
  exit 1
fi

start_server

while true; do
  if [[ -n "$SERVER_PID" ]] && ! kill -0 "$SERVER_PID" 2>/dev/null; then
    log "app exited unexpectedly, restarting"
    start_server
  fi

  if stamp_changed; then
    log "source changes detected"
    if build_app; then
      restart_app
    else
      log "build failed, keeping previous version running"
    fi
  fi

  sleep "$POLL_SECONDS"
done
