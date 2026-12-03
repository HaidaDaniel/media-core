#!/usr/bin/env bash
# Structural verification for the opt-in acquire timer units. No systemd or
# root privileges are required; this is a deterministic local contract check.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
service="$root/deploy/media-core-acquire.service"
timer="$root/deploy/media-core-acquire.timer"

for path in "$service" "$timer"; do
  if [ ! -f "$path" ]; then
    echo "missing unit: $path" >&2
    exit 1
  fi
done

python3 - "$service" "$timer" <<'PY'
import sys
from pathlib import Path
service = Path(sys.argv[1]).read_text()
timer = Path(sys.argv[2]).read_text()
required_service = ["Type=oneshot", "ExecStart=/usr/bin/media-core acquire tick", "TimeoutStartSec=", "MemoryMax="]
required_timer = ["Persistent=true", "OnCalendar=", "RandomizedDelaySec=", "Unit=media-core-acquire.service"]
for token in required_service:
    assert token in service, f"service missing {token}"
for token in required_timer:
    assert token in timer, f"timer missing {token}"
assert "Type=simple" not in service and "Restart=always" not in service
print("acquire units ok")
PY
