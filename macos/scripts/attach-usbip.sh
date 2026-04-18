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

if [ -z "$HOST" ] || [ -z "$PORT" ] || [ -z "$BUSID" ]; then
  echo "usage: attach-usbip.sh --host <host> --port <port> --busid <busid>" >&2
  exit 2
fi

if ! command -v usbip >/dev/null 2>&1; then
  echo "usbip client is not installed on this Mac; configure REMOTE_USB_ATTACH_COMMAND to a real macOS USB importer" >&2
  exit 1
fi

if [ "$PORT" != "3240" ]; then
  echo "usbip CLI usually expects the default TCP port 3240; got $PORT" >&2
fi

exec usbip attach -r "$HOST" -b "$BUSID"
