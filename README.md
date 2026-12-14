# Vitess Query Governance

Vitess Query Governance is an opt-in engineering layer built on the Vitess upstream codebase. It adds bounded query cost observation, budget admission, tail-latency attribution, hotspot diagnosis, SLO-aware admission, transaction lifecycle records, and plan regression primitives without changing the default VTGate path.

## Architecture

```text
SQL -> Planner -> VCursorImpl.ExecuteMultiShard
                    | admission / scheduler
                    | shard + RPC counters
                    | bounded tail / hotspot / transaction observers
                    v
                 tablet execution -> result merge
```

The integration point is `executorcontext.VCursorConfig.Intelligence`. It is nil by default. Configure `intelligence.NewRuntime(...)` only for an explicitly enabled VTGate deployment. The runtime stores no bind variables or credentials.

## Seven contributions

1. Cost and amplification observation at the real multi-shard execution entry.
2. Shard/RPC/result budget admission with dry-run support and cancellation-safe release.
3. Bounded execution-stage latency observations.
4. Sliding-window-style hotspot counters and bounded Top-K diagnosis.
5. Context-aware bounded concurrency admission.
6. Bounded transaction lifecycle event storage.
7. Stable query fingerprints and routing/plan comparison primitives.

## Quick start

```bash
go test ./go/vt/vtgate/intelligence ./go/vt/vtgate/executorcontext
go test -race ./go/vt/vtgate/intelligence
```

The race command requires CGO and a C compiler. Full Vitess end-to-end tests require the normal Vitess build prerequisites and a running local cluster.

## Status and evidence

The current evidence is recorded in `docs/validation.md`. Real MySQL/Vitess cluster metrics are only recorded after a cluster run; unavailable infrastructure is not represented as a passing result.

This project is based on Vitess upstream. See `LICENSE`, `NOTICE`, and `CHANGELOG.md`.

---

## 中文说明

本项目基于 Vitess 上游源码，向 VTGate 增加默认关闭、边界受控的查询治理能力。真实入口位于 `VCursorImpl.ExecuteMultiShard`，通过 `VCursorConfig.Intelligence` 显式开启；默认路径保持兼容。

七项能力、快速启动和验证边界见上文及 `docs/validation.md`。项目不记录 SQL 参数、密码或连接凭证。
