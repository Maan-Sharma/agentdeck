package tmux

import (
	"context"
	"testing"
)

func TestVersion(t *testing.T) {
	client := New("agentdeck")

	version, err := client.Version(context.Background())
	if err != nil {
		t.Fatalf("could not get tmux version: %v", err)
	}

	if version == "" {
		t.Fatal("expected a tmux version, got empty string")
	}

	t.Logf("Detected tmux version: %s", version)
}
