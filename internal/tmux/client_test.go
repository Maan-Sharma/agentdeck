package tmux

import (
	"context"
	"fmt"
	"os"
	"strings"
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

	err := client.CreateSession(ctx, "test-session", "/tmp")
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

	err := client.CreateSession(context.Background(), "   ", "/tmp")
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

	err := client.CreateSession(ctx, "session-one", "/tmp")
	if err != nil {
		t.Fatalf("could not create first session: %v", err)
	}

	err = client.CreateSession(ctx, "session-two", "/tmp")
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

func TestSendKeys(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-send-test-%d", os.Getpid())
	client := New(socketName)
	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "send-test", "/tmp")
	if err != nil {
		t.Fatalf("could not create session: %v", err)
	}

	err = client.SendKeys(ctx, "send-test", "echo", "hello-agentdeck", "Enter")
	if err != nil {
		t.Fatalf("could not send keys: %v", err)
	}

	output, err := client.run(ctx, "capture-pane", "-t", "send-test", "-p")
	if err != nil {
		t.Fatalf("could not capture pane: %v", err)
	}

	if !strings.Contains(string(output), "hello-agentdeck") {
		t.Fatalf("expected command output to contain hello-agentdeck, got:\n%s", output)
	}
}

func TestCapturePane(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-capture-test-%d", os.Getpid())
	client := New(socketName)
	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "capture-test", "/tmp")
	if err != nil {
		t.Fatalf("could not create session: %v", err)
	}

	err = client.SendKeys(
		ctx,
		"capture-test",
		"echo",
		"hello-from-agentdeck",
		"Enter",
	)
	if err != nil {
		t.Fatalf("could not send command: %v", err)
	}

	output, err := client.CapturePane(ctx, "capture-test")
	if err != nil {
		t.Fatalf("could not capture pane: %v", err)
	}

	if !strings.Contains(output, "hello-from-agentdeck") {
		t.Fatalf("expected output to contain command result, got:\n%s", output)
	}
}

func TestKillSession(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-kill-test-%d", os.Getpid())
	client := New(socketName)
	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "kill-test", "/tmp")
	if err != nil {
		t.Fatalf("could not create session: %v", err)
	}

	err = client.KillSession(ctx, "kill-test")
	if err != nil {
		t.Fatalf("could not kill session: %v", err)
	}

	_, err = client.run(ctx, "has-session", "-t", "kill-test")
	if err == nil {
		t.Fatal("expected session to no longer exist")
	}
}

func TestGetSession(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-get-test-%d", os.Getpid())
	client := New(socketName)
	ctx := context.Background()

	t.Cleanup(func() {
		_, _ = client.run(ctx, "kill-server")
	})

	err := client.CreateSession(ctx, "get-test", "/tmp")
	if err != nil {
		t.Fatalf("could not create session: %v", err)
	}

	session, err := client.GetSession(ctx, "get-test")
	if err != nil {
		t.Fatalf("could not get session: %v", err)
	}

	if session.Name != "get-test" {
		t.Errorf("expected session name get-test, got %q", session.Name)
	}

	if session.ID == "" {
		t.Error("expected a non-empty session ID")
	}

	if session.Windows != 1 {
		t.Errorf("expected 1 window, got %d", session.Windows)
	}
}
func TestCreateSessionUsesWorkingDirectory(t *testing.T) {
	ctx := context.Background()

	socketName := fmt.Sprintf("agentdeck-directory-test-%d", os.Getpid())
	sessionName := fmt.Sprintf("directory-test-%d", os.Getpid())

	client := New(socketName)
	directory := "/tmp"

	t.Cleanup(func() {
		_ = client.KillSession(context.Background(), sessionName)
	})

	err := client.CreateSession(ctx, sessionName, directory)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	output, err := client.run(
		ctx,
		"display-message",
		"-p",
		"-t", sessionName,
		"#{pane_current_path}",
	)
	if err != nil {
		t.Fatalf("failed to get pane directory: %v", err)
	}

	actualDirectory := strings.TrimSpace(string(output))

	if actualDirectory != directory {
		t.Fatalf(
			"expected working directory %q, got %q",
			directory,
			actualDirectory,
		)
	}
}
