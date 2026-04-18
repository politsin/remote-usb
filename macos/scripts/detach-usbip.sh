#!/bin/sh

set -eu

HOST=""
PORT=""
BUSID=""

while [ "$#" -gt 0 ]; do
  case "$1" in
    --host)
      HOST="${2:-}"
      shift 2
      ;;
    --port)
      PORT="${2:-}"
      shift 2
      ;;
    --busid)
      BUSID="${2:-}"
      shift 2
      ;;
    *)
      echo "unknown argument: $1" >&2
      exit 2
      ;;
  esac
done

if [ -z "$BUSID" ]; then
  echo "usage: detach-usbip.sh --host <host> --port <port> --busid <busid>" >&2
  exit 2
fi

if ! command -v usbip >/dev/null 2>&1; then
  echo "usbip client is not installed on this Mac; configure REMOTE_USB_DETACH_COMMAND to a real macOS USB importer" >&2
  exit 1
fi

USBIP_PORT="$(usbip port 2>/dev/null || true)"
VHCI_PORT="$(printf '%s\n' "$USBIP_PORT" | awk -v host="$HOST" -v busid="$BUSID" '
  /^Port / {
    current=$2
    sub(/:$/, "", current)
  }
  $0 ~ ("usbip://" host ":") && index($0, "/" busid) > 0 {
    print current
    exit
  }
')"

if [ -z "$VHCI_PORT" ]; then
  echo "no imported usbip port found for $HOST/$BUSID" >&2
  exit 1
fi

exec usbip detach -p "$VHCI_PORT"
