# ood-burst-adapter

[![CI](https://github.com/scttfrdmn/ood-burst-adapter/actions/workflows/ci.yml/badge.svg)](https://github.com/scttfrdmn/ood-burst-adapter/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/scttfrdmn/ood-burst-adapter)](https://goreportcard.com/report/github.com/scttfrdmn/ood-burst-adapter)
[![codecov](https://codecov.io/gh/scttfrdmn/ood-burst-adapter/branch/main/graph/badge.svg)](https://codecov.io/gh/scttfrdmn/ood-burst-adapter)
[![Go Reference](https://pkg.go.dev/badge/github.com/scttfrdmn/ood-burst-adapter.svg)](https://pkg.go.dev/github.com/scttfrdmn/ood-burst-adapter)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A burst-routing OOD adapter that **transparently overflows jobs to AWS when the local HPC
cluster is busy**. Researchers submit one job spec; the adapter checks local scheduler queue
depth and decides the backend. Part of the
[aws-openondemand](https://github.com/scttfrdmn/aws-openondemand) ecosystem.

A thin dispatcher: it shells out to the local and cloud adapter binaries and holds no AWS
credentials of its own. It **complements** the
[`aws-slurm-burst`](https://github.com/scttfrdmn/aws-slurm-burst) tooling (Slurm-side
bursting) rather than replacing it — this operates at the OOD adapter layer.

## How it works

```
submit → probe local pending-queue depth
       → depth <  threshold → local adapter   → return "local:<job-id>"
       → depth >= threshold → cloud adapter    → return "cloud:<job-id>"

status/delete/info → decode the prefix → route to local or cloud adapter
```

The returned job ID encodes the destination (`local:` / `cloud:`) so subsequent commands
resolve the right adapter from the same `--local-adapter` / `--cloud-adapter` flags.

## Usage

```bash
ood-burst-adapter submit \
  --local-adapter /usr/local/lib/ood-adapters/ood-slurm-adapter \
  --cloud-adapter /usr/local/lib/ood-adapters/ood-aws-batch-adapter \
  --queue-threshold 10 --region us-west-2 < job.json
# -> "cloud:abc-123"  (or "local:12345")

ood-burst-adapter status cloud:abc-123 \
  --cloud-adapter /usr/local/lib/ood-adapters/ood-aws-batch-adapter --region us-west-2
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--local-adapter` | *(required)* | path to the local Slurm/PBS OOD adapter binary |
| `--cloud-adapter` | *(required)* | path to the cloud (Batch/Fargate) OOD adapter binary |
| `--queue-threshold` | `10` | burst to cloud when pending local jobs ≥ this |
| `--scheduler` | `slurm` | local scheduler: `slurm` or `pbs` |
| `--region` | `us-east-1` | AWS region (passed to the cloud adapter) |

Queue depth comes from `squeue -h -t pending` (Slurm) or `qstat` state `Q` (PBS).

## License

MIT — see [LICENSE](LICENSE).
