# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-05-30

### Added
- Initial release — a burst-routing dispatcher for the aws-openondemand ecosystem
  (aws-openondemand#5). Submits to the local HPC cluster when its queue is shallow and
  bursts to an AWS backend adapter when the local pending queue is at or above a threshold.
- `submit` probes local scheduler queue depth (`squeue -h -t pending` for Slurm, `qstat`
  state `Q` for PBS), routes to `--local-adapter` or `--cloud-adapter` accordingly, and
  returns a destination-prefixed job ID (`local:<id>` / `cloud:<id>`).
- `status`/`delete`/`info` decode the prefix and route back to the owning adapter.
- Pure, table-driven tests: the burst `Decide(depth, threshold)`, Slurm/PBS queue-count
  parsing, the prober (with an injected command runner — no live scheduler), and the job-ID
  codec.
- Flags `--local-adapter`, `--cloud-adapter`, `--queue-threshold`, `--scheduler`, `--region`.
  Holds no AWS credentials itself; complements aws-slurm-burst rather than replacing it.
- CI with pinned action SHAs; tag-triggered goreleaser release (cosign-signed multi-arch).
