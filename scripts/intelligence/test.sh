#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=1
go test -count=1 ./go/vt/vtgate/intelligence ./go/vt/vtgate/executorcontext
go test -race -count=1 ./go/vt/vtgate/intelligence
