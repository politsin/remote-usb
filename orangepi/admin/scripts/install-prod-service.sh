#!/usr/bin/env bash

set -Eeuo pipefail

SERVICE_NAME="webcam.service"
SERVICE_FILE="/etc/systemd/system/$SERVICE_NAME"
ROOT="/opt/app/webcam"
NODE_BIN="${NODE_BIN:-/usr/bin/node}"
SERVER_ENTRY="$ROOT/dist/server/server/index.js"

usage() {
  cat <<'EOF'
Usage:
  ./scripts/install-prod-service.sh enable
  ./scripts/install-prod-service.sh disable
  ./scripts/install-prod-service.sh restart
  ./scripts/install-prod-service.sh status
EOF
}

require_root() {
  if [[ "$(id -u)" -ne 0 ]]; then
    echo "Run as root."
    exit 1
  fi
}

install_unit() {
  cat >"$SERVICE_FILE" <<EOF
[Unit]
Description=Webcam UI production service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=$ROOT
Environment=NODE_ENV=production
Environment=PORT=8080
Environment=TMPDIR=/run/webcam-tmp
RuntimeDirectory=webcam-tmp
ExecStart=$NODE_BIN $SERVER_ENTRY
Restart=always
RestartSec=2
StandardOutput=null
StandardError=null
SyslogLevel=emerg

[Install]
WantedBy=multi-user.target
EOF
}

enable_service() {
  require_root

  if [[ ! -x "$NODE_BIN" ]]; then
    echo "Node binary not found at $NODE_BIN"
    exit 1
  fi

  if [[ ! -f "$SERVER_ENTRY" ]]; then
    echo "Server entry not found at $SERVER_ENTRY"
    exit 1
  fi

  install_unit
  systemctl daemon-reload
  systemctl enable --now "$SERVICE_NAME"
  systemctl status "$SERVICE_NAME" --no-pager
}

disable_service() {
  require_root

  if systemctl list-unit-files | grep -q "^$SERVICE_NAME"; then
    systemctl disable --now "$SERVICE_NAME"
  fi

  rm -f "$SERVICE_FILE"
  systemctl daemon-reload
}

restart_service() {
  require_root
  systemctl restart "$SERVICE_NAME"
  systemctl status "$SERVICE_NAME" --no-pager
}

show_status() {
  systemctl status "$SERVICE_NAME" --no-pager || true
}

case "${1:-}" in
  enable)
    enable_service
    ;;
  disable)
    disable_service
    ;;
  restart)
    restart_service
    ;;
  status)
    show_status
    ;;
  *)
    usage
    exit 1
    ;;
esac
