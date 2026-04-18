#!/usr/bin/env bash

set -Eeuo pipefail

SERVICE_NAME="webcam.service"
SERVICE_FILE="/etc/systemd/system/$SERVICE_NAME"
ROOT="/opt/app/webcam"
RUNNER="$ROOT/scripts/run-managed.sh"

usage() {
  cat <<'EOF'
Usage:
  ./scripts/autostart.sh enable
  ./scripts/autostart.sh disable
  ./scripts/autostart.sh restart
  ./scripts/autostart.sh status
  ./scripts/autostart.sh logs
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
Description=Webcam UI managed service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=$ROOT
ExecStart=$RUNNER
Restart=always
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF
}

enable_service() {
  require_root
  chmod +x "$RUNNER" "$ROOT/scripts/autostart.sh"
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

show_logs() {
  journalctl -u "$SERVICE_NAME" -n 100 --no-pager || true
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
  logs)
    show_logs
    ;;
  *)
    usage
    exit 1
    ;;
esac
