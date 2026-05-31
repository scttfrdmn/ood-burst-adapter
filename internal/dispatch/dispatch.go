// Package dispatch shells out to a backend's adapter binary and encodes/decodes
// the backend-prefixed job IDs the burst adapter returns to OOD.
package dispatch

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// EncodeID prefixes an inner job ID with its backend: "slurm:12345".
func EncodeID(backend, innerID string) string {
	return backend + ":" + innerID
}

// DecodeID splits a "<backend>:<inner-id>" job ID. The inner ID may contain
// colons (e.g. an ARN), so only the first colon separates.
func DecodeID(jobID string) (backend, innerID string, err error) {
	i := strings.IndexByte(jobID, ':')
	if i <= 0 || i == len(jobID)-1 {
		return "", "", fmt.Errorf("malformed job id %q: expected <backend>:<inner-id>", jobID)
	}
	return jobID[:i], jobID[i+1:], nil
}

// Run executes argv, feeds stdin (may be nil), returns stdout, streams stderr.
func Run(ctx context.Context, argv []string, stdin []byte) ([]byte, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	c := exec.CommandContext(ctx, argv[0], argv[1:]...)
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("%v: %w", argv, err)
	}
	return out.Bytes(), nil
}
