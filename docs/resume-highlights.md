# Vitess Query Governance — Resume Highlights

## 技术栈

Go 1.27.4、Vitess VTGate、MySQL 8、Goroutine/Context、GitHub Actions、Linux race detector。

## 项目描述

基于 Vitess 原生 VTGate 执行链路实现可选查询治理层，覆盖分片成本、资源预算、尾延迟、热点诊断、自适应调度、分布式事务生命周期和计划回归检测。

## 七项独立贡献

1. 在 `VCursorImpl.ExecuteMultiShard` 和流式入口接入分片/RPC预算与执行观测。
2. 实现有界成本、结果放大和延迟诊断。
3. 实现分片级延迟、EWMA 热点和 Top-K 统计。
4. 实现成本加权、自适应并发、取消感知调度。
5. 在 `TxConn` 的 BEGIN、COMMIT、2PC PREPARE、ROLLBACK 路径接入事务生命周期记录。
6. 将真实 `engine.PrimitiveDescription` 转换为语义 `PlanNode` 并生成计划指纹。
7. 提供 Disabled、Observe、Enforce 模式和 Linux CI 验证流程。

## 可复现实验数据

组件 Benchmark（Windows amd64，Intel Core Ultra 7 270K Plus）：

| Component | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| AdaptiveAdmission | 85.96 | 0 | 0 |
| PlanFingerprint | 131.0 | 32 | 3 |
| TxTransition | 22.78 | 0 | 0 |

以上为组件级 Benchmark，不代表真实数据库集群性能。真实双分片集群指标由 GitHub Linux CI 产生后追加到 `docs/validation.md`。

## 简历项目经历

- 深入 Vitess VTGate `VCursorImpl.ExecuteMultiShard` 执行链路，构建可选的分片成本、RPC预算和尾延迟治理机制。
- 实现基于查询分片成本的自适应并发调度，支持 Context 取消、资源释放、EWMA反馈和过载恢复。
- 在 Vitess `TxConn` BEGIN/COMMIT/2PC/ROLLBACK 路径加入有界事务生命周期与不确定提交诊断。
- 基于真实 Vitess Primitive 算子树生成语义计划指纹，识别 Single-Shard 到 Scatter 的路由退化。
- 使用 Go Benchmark、Linux race detector 和 GitHub Actions 建立可复现的 VTGate 工程验证流程。

## 复现命令

```bash
go test -count=1 ./go/vt/vtgate/intelligence ./go/vt/vtgate/executorcontext
go test -race -count=1 ./go/vt/vtgate/intelligence ./go/vt/vtgate/executorcontext
go test -run '^$' -bench . -benchmem ./go/vt/vtgate/intelligence
```

测试类型严格区分为组件 Benchmark、Mock/单元测试和真实 Vitess/MySQL 端到端测试。
