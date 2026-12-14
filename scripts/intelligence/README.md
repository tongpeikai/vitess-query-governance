# Local Linux validation

These scripts are intentionally small and non-privileged. They assume Go 1.27.4, GCC, MySQL 8, and the normal Vitess build tools are available in WSL2.

```bash
./scripts/intelligence/start.sh
./scripts/intelligence/test.sh
./scripts/intelligence/stop.sh
```

The scripts keep runtime state under `$HOME/vitess-intelligence-data`, use two local shard directories, and do not require Docker or Kubernetes.
