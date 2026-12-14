#!/usr/bin/env bash
set -euo pipefail
root="${VITESS_INTELLIGENCE_DATA:-$HOME/vitess-intelligence-data}"
mkdir -p "$root/shard0" "$root/shard1" "$root/log"
echo "Prepared two isolated MySQL data directories under $root."
echo "Start MySQL instances with the local Vitess mysqlctl configuration before running cluster tests."
