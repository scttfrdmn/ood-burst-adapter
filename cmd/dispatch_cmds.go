package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/scttfrdmn/ood-burst-adapter/internal/dispatch"
	"github.com/spf13/cobra"
)

// resolveBin maps a job-ID destination prefix back to an adapter binary + the
// region args it expects (cloud takes --region; local does not).
func resolveBin(dest string) ([]string, error) {
	switch dest {
	case destLocal:
		if localAdapter == "" {
			return nil, fmt.Errorf("--local-adapter is required to act on a local: job")
		}
		return []string{localAdapter}, nil
	case destCloud:
		if cloudAdapter == "" {
			return nil, fmt.Errorf("--cloud-adapter is required to act on a cloud: job")
		}
		return []string{cloudAdapter, "--region", region}, nil
	default:
		return nil, fmt.Errorf("unknown job destination %q (expected local: or cloud:)", dest)
	}
}

func passThrough(sub, jobID string) error {
	dest, innerID, err := dispatch.DecodeID(jobID)
	if err != nil {
		return err
	}
	base, err := resolveBin(dest)
	if err != nil {
		return err
	}
	// argv: <bin> [--region R] <sub> <inner-id>
	argv := append([]string{base[0], sub, innerID}, base[1:]...)
	out, err := dispatch.Run(context.Background(), argv, nil)
	if len(out) > 0 {
		fmt.Fprint(os.Stdout, string(out))
	}
	return err
}

var statusCmd = &cobra.Command{
	Use:   "status <local|cloud:inner-id>",
	Short: "Route status to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("status", args[0]) },
}

var deleteCmd = &cobra.Command{
	Use:   "delete <local|cloud:inner-id>",
	Short: "Route delete to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("delete", args[0]) },
}

var infoCmd = &cobra.Command{
	Use:   "info <local|cloud:inner-id>",
	Short: "Route info to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("info", args[0]) },
}

func init() {
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(infoCmd)
}
