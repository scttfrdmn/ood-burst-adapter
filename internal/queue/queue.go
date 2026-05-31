// Package queue probes local HPC scheduler queue depth and decides whether a
// job should run locally or burst to the cloud. The decision is pure and
// unit-tested; the probe shells out to squeue/qstat via an injectable runner.
package queue

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Scheduler identifies the local batch scheduler.
type Scheduler string

const (
	Slurm Scheduler = "slurm"
	PBS   Scheduler = "pbs"
)

// CommandRunner executes a command and returns its stdout; swapped out in tests.
type CommandRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

func execRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("%s %v: %w", name, args, err)
	}
	return out, nil
}

// Prober reports the number of pending jobs in the local scheduler queue.
type Prober struct {
	Scheduler Scheduler
	Run       CommandRunner
}

// NewProber returns a Prober for the scheduler, defaulting to Slurm and using
// os/exec when run is nil.
func NewProber(s Scheduler, run CommandRunner) *Prober {
	if s != Slurm && s != PBS {
		s = Slurm
	}
	if run == nil {
		run = execRunner
	}
	return &Prober{Scheduler: s, Run: run}
}

// Depth returns the count of pending/queued jobs.
//   - Slurm: `squeue -h -t pending -o %i` → one job id per line.
//   - PBS:   `qstat` → count lines in state "Q".
func (p *Prober) Depth(ctx context.Context) (int, error) {
	switch p.Scheduler {
	case PBS:
		out, err := p.Run(ctx, "qstat")
		if err != nil {
			return 0, err
		}
		return CountPBSQueued(string(out)), nil
	default:
		out, err := p.Run(ctx, "squeue", "-h", "-t", "pending", "-o", "%i")
		if err != nil {
			return 0, err
		}
		return CountNonEmptyLines(string(out)), nil
	}
}

// CountNonEmptyLines counts non-blank lines — Slurm's pending job ids.
func CountNonEmptyLines(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// CountPBSQueued counts jobs in PBS state "Q" from `qstat` default output. Each
// job row's 5th whitespace field is the state column.
func CountPBSQueued(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 5 && fields[4] == "Q" {
			n++
		}
	}
	return n
}

// Decide reports whether to burst to the cloud: true when the local queue depth
// is at or above the threshold.
func Decide(depth, threshold int) (burst bool) {
	return depth >= threshold
}
