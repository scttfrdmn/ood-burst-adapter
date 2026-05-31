package queue

import (
	"context"
	"errors"
	"testing"
)

func TestDecide(t *testing.T) {
	tests := []struct {
		depth, threshold int
		burst            bool
	}{
		{0, 10, false},
		{9, 10, false},
		{10, 10, true},  // at threshold → burst
		{50, 10, true},
		{0, 0, true},    // threshold 0 → always burst
	}
	for _, tt := range tests {
		if got := Decide(tt.depth, tt.threshold); got != tt.burst {
			t.Errorf("Decide(%d,%d) = %v, want %v", tt.depth, tt.threshold, got, tt.burst)
		}
	}
}

func TestCountNonEmptyLines(t *testing.T) {
	cases := map[string]int{
		"":                 0,
		"\n\n":             0,
		"123":              1,
		"123\n124\n125":    3,
		"123\n\n124\n":     2,
	}
	for in, want := range cases {
		if got := CountNonEmptyLines(in); got != want {
			t.Errorf("CountNonEmptyLines(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestCountPBSQueued(t *testing.T) {
	// qstat-style: Job-ID Name User Time-Use S Queue
	out := `Job id    Name   User   Time Use S Queue
----      ----   ----   -------- - -----
1.srv     jobA   alice  00:01:00 R batch
2.srv     jobB   bob    0        Q batch
3.srv     jobC   carol  0        Q batch
4.srv     jobD   dave   00:02:00 C batch`
	if got := CountPBSQueued(out); got != 2 {
		t.Errorf("CountPBSQueued = %d, want 2", got)
	}
}

func TestProberDepthSlurm(t *testing.T) {
	runner := func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name != "squeue" {
			t.Fatalf("expected squeue, got %s", name)
		}
		return []byte("1001\n1002\n1003\n"), nil
	}
	p := NewProber(Slurm, runner)
	got, err := p.Depth(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Errorf("Depth = %d, want 3", got)
	}
}

func TestProberDepthError(t *testing.T) {
	runner := func(_ context.Context, _ string, _ ...string) ([]byte, error) {
		return nil, errors.New("squeue not found")
	}
	if _, err := NewProber(Slurm, runner).Depth(context.Background()); err == nil {
		t.Error("expected error from failing probe, got nil")
	}
}

func TestNewProberDefaults(t *testing.T) {
	if NewProber("nonsense", nil).Scheduler != Slurm {
		t.Error("unknown scheduler should default to Slurm")
	}
}
