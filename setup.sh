#!/bin/bash

set -e

BINARY="$(cd "$(dirname "$0")" && pwd)/browser-bridge"
MANIFEST_DIR="$HOME/Library/Application Support/Mozilla/NativeMessagingHosts"
MANIFEST="$MANIFEST_DIR/browser_bridge.json"

if [ ! -f "$BINARY" ]; then
  echo "binary not found, building..."
  go build -o "$BINARY" "$(dirname "$0")"
fi

mkdir -p "$MANIFEST_DIR"

cat > "$MANIFEST" <<EOF
{
  "name": "browser_bridge",
  "description": "browser-bridge native messaging host",
  "path": "$BINARY",
  "type": "stdio",
  "allowed_extensions": ["browser-bridge@local"]
}
EOF

echo "installed: $MANIFEST"
