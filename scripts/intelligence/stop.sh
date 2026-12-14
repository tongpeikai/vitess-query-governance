#!/usr/bin/env bash
set -euo pipefail
root="${VITESS_INTELLIGENCE_DATA:-$HOME/vitess-intelligence-data}"
if [[ -d "$root" ]]; then
  for pid in "$root"/*.pid; do [[ -f "$pid" ]] && kill "$(cat "$pid")" 2>/dev/null || true; done
fi
echo "Stopped recorded local intelligence processes."
