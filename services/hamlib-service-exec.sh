#!/bin/sh
set -eu

KIND="$1"
ID="$2"

case "$KIND" in
  rig)
    JSON_FILE="/etc/hamlib_rest_api/rigctld.json"
    BIN="rigctld"
    ;;
  rot)
    JSON_FILE="/etc/hamlib_rest_api/rotctld.json"
    BIN="rotctld"
    ;;
  *)
    echo "Unknown kind: $KIND" >&2
    exit 1
    ;;
esac

CONFIG=$(jq -r --argjson id "$ID" '.[] | select(.id == $id)' "$JSON_FILE")
if [ -z "$CONFIG" ]; then
  echo "Error: Did not find a configuration for $KIND #$ID in $JSON_FILE" >&2
  exit 1
fi

MODEL=$(printf '%s' "$CONFIG" | jq -r '.model')
SPEED=$(printf '%s' "$CONFIG" | jq -r '.baudrate')
DEV_PATH=$(printf '%s' "$CONFIG" | jq -r '.device')
PORT=$(printf '%s' "$CONFIG" | jq -r '.port')

if [ "$DEV_PATH" = "dummy" ] || [ -z "$DEV_PATH" ]; then
  exec "$BIN" -m "$MODEL" -s "$SPEED" -t "$PORT"
else
  exec "$BIN" -m "$MODEL" -r "$DEV_PATH" -s "$SPEED" -t "$PORT"
fi