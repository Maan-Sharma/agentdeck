package session

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Maan-Sharma/agentdeck/internal/tmux"
)

func TestNewID(t *testing.T) {
	firstID, err := newID()
	if err != nil {
		t.Fatalf("failed to generate first ID: %v", err)
	}

	secondID, err := newID()
	if err != nil {
		t.Fatalf("failed to generate second ID: %v", err)
	}

	// IDs should be unique.
	if firstID == secondID {
		t.Fatal("expected unique IDs, got identical IDs")
	}

	// UUID strings should contain 36 characters.
	if len(firstID) != 36 {
		t.Fatalf("expected ID length 36, got %d", len(firstID))
	}

	// Remove hyphens and verify hexadecimal encoding.
	rawID := strings.ReplaceAll(firstID, "-", "")

	decoded, err := hex.DecodeString(rawID)
	if err != nil {
		t.Fatalf("invalid hexadecimal ID: %v", err)
	}

	if len(decoded) != 16 {
		t.Fatalf("expected 16 bytes, got %d", len(decoded))
	}

	// UUID version should be 4.
	if firstID[14] != '4' {
		t.Fatalf("expected UUID version 4, got %c", firstID[14])
	}

	// UUID variant should be 8, 9, a, or b.
	variant := firstID[19]
	if !strings.ContainsRune("89ab", rune(variant)) {
		t.Fatalf("invalid UUID variant: %c", variant)
	}
}

func TestCreate(t *testing.T) {
	socketName := fmt.Sprintf("agentdeck-session-test-%d", os.Getpid())
	sessionName := fmt.Sprintf("test-session-%d", os.Getpid())

	client := tmux.New(socketName)
	manager := NewManager(client)

	t.Cleanup(func() {
		_ = client.KillSession(context.Background(), sessionName)
	})

	ctx := context.Background()

	created, err := manager.Create(
		ctx,
		sessionName,
		"claude",
		"agentdeck",
		"/home/mann/agentdeck",
	)

	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	if created.ID == "" {
		t.Fatal("expected AgentDeck session ID, got empty ID")
	}

	if created.Name != sessionName {
		t.Fatalf("expected name %q, got %q", sessionName, created.Name)
	}

	if created.Agent != "claude" {
		t.Fatalf("expected agent claude, got %q", created.Agent)
	}

	if created.Project != "agentdeck" {
		t.Fatalf("expected project agentdeck, got %q", created.Project)
	}

	if created.Directory != "/home/mann/agentdeck" {
		t.Fatalf("unexpected directory: %q", created.Directory)
	}

	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatal("expected creation and update timestamps")
	}

	if created.UpdatedAt.Before(created.CreatedAt) {
		t.Fatal("updated time cannot be before creation time")
	}

	// Verify that the session actually exists in tmux.
	tmuxSession, err := client.GetSession(ctx, sessionName)
	if err != nil {
		t.Fatalf("could not find created tmux session: %v", err)
	}

	if tmuxSession.Name != sessionName {
		t.Fatalf("expected tmux session %q, got %q",
			sessionName, tmuxSession.Name)
	}
}
