package tmux

import (
	"context"
	"fmt"
	"os"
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

func TestCreateSession(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-test-%d", os.Getpid())
	client := New(socketName)

	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "test-session")
	if err != nil {
		t.Fatalf("could not create tmux session: %v", err)
	}

	_, err = client.run(ctx, "has-session", "-t", "test-session")
	if err != nil {
		t.Fatalf("expected session to exist: %v", err)
	}

	t.Log("Session created successfully")
}

func TestCreateSessionRejectsEmptyName(t *testing.T) {
	client := New("agentdeck-test-empty")

	err := client.CreateSession(context.Background(), "   ")
	if err == nil {
		t.Fatal("expected an error for an empty session name")
	}
}

func TestListSessions(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-list-test-%d", os.Getpid())
	client := New(socketName)
	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "session-one")
	if err != nil {
		t.Fatalf("could not create first session: %v", err)
	}

	err = client.CreateSession(ctx, "session-two")
	if err != nil {
		t.Fatalf("could not create second session: %v", err)
	}

	sessions, err := client.ListSessions(ctx)
	if err != nil {
		t.Fatalf("could not list sessions: %v", err)
	}

	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}

	found := make(map[string]bool)

	for _, session := range sessions {
		found[session.Name] = true

		if session.ID == "" {
			t.Errorf("session %q has an empty ID", session.Name)
		}

		if session.Windows != 1 {
			t.Errorf(
				"expected 1 window for %q, got %d",
				session.Name,
				session.Windows,
			)
		}
	}

	if !found["session-one"] || !found["session-two"] {
		t.Errorf("expected both sessions, got %+v", sessions)
	}
}
