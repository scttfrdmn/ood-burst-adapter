package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/scttfrdmn/ood-burst-adapter/internal/dispatch"
	"github.com/scttfrdmn/ood-burst-adapter/internal/queue"
	"github.com/spf13/cobra"
)

// Job-ID prefixes. We encode the *destination class* (local vs cloud) rather
// than a specific backend, because status/delete resolve the binary from the
// same --local-adapter / --cloud-adapter flags.
const (
	destLocal = "local"
	destCloud = "cloud"
)

var submitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Route to local or cloud based on local queue depth",
	RunE: func(cmd *cobra.Command, args []string) error {
		if localAdapter == "" || cloudAdapter == "" {
			return fmt.Errorf("--local-adapter and --cloud-adapter are both required")
		}
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read job spec: %w", err)
		}

		ctx := context.Background()
		prober := queue.NewProber(queue.Scheduler(scheduler), nil)
		depth, err := prober.Depth(ctx)
		if err != nil {
			return fmt.Errorf("probe local queue: %w", err)
		}

		dest, bin, extra := destLocal, localAdapter, []string{"submit"}
		if queue.Decide(depth, queueThreshold) {
			dest, bin, extra = destCloud, cloudAdapter, []string{"submit", "--region", region}
		}
		fmt.Fprintf(os.Stderr, "burst: local pending=%d threshold=%d -> %s\n", depth, queueThreshold, dest)

		out, err := dispatch.Run(ctx, append([]string{bin}, extra...), raw)
		if err != nil {
			return err
		}
		innerID := strings.TrimSpace(string(out))
		fmt.Println(dispatch.EncodeID(dest, innerID))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(submitCmd)
}
