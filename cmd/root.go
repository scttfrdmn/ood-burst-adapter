// Package cmd implements the ood-burst-adapter CLI: a dispatcher that submits a
// job to the local HPC cluster when its queue is shallow, or bursts to an AWS
// backend adapter when the local queue is deep.
package cmd

import (
	"github.com/spf13/cobra"
)

var version = "dev" // overridden at release time via -ldflags -X .../cmd.version

var (
	region         string
	localAdapter   string
	cloudAdapter   string
	queueThreshold int
	scheduler      string
)

var rootCmd = &cobra.Command{
	Version: version,
	Use:     "ood-burst-adapter",
	Short:   "Submit to the local HPC cluster, or burst to AWS when the local queue is busy",
	Long: `ood-burst-adapter transparently overflows jobs to AWS when the local HPC cluster
is busy. On submit it probes the local scheduler's pending-queue depth: below the
threshold the job goes to the local adapter (returned as "local:<id>"); at or above
it bursts to the cloud adapter (returned as "<backend>:<id>"). status/delete decode
the prefix and route back to the right adapter.

A thin dispatcher — it shells out to the local and cloud adapter binaries and holds
no AWS credentials of its own. It complements the aws-slurm-burst tooling rather than
replacing it.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&region, "region", "us-east-1", "AWS region (passed through to the cloud adapter)")
	pf.StringVar(&localAdapter, "local-adapter", "", "path to the local Slurm/PBS OOD adapter binary (required)")
	pf.StringVar(&cloudAdapter, "cloud-adapter", "", "path to the cloud (Batch/Fargate) OOD adapter binary (required)")
	pf.IntVar(&queueThreshold, "queue-threshold", 10, "burst to cloud when pending local jobs >= this")
	pf.StringVar(&scheduler, "scheduler", "slurm", "local scheduler: slurm or pbs")
}
