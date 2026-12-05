package session

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/Maan-Sharma/agentdeck/internal/tmux"
)

// Session represents an AgentDeck-managed session.
type Session struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Agent     string    `json:"agent"`
	Project   string    `json:"project"`
	Directory string    `json:"directory"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Manager coordinates AgentDeck session operations.
type Manager struct {
	tmuxClient *tmux.Client
}

// NewManager creates a new session manager.
func NewManager(tmuxClient *tmux.Client) *Manager {
	return &Manager{
		tmuxClient: tmuxClient,
	}
}

func (m *Manager) Create(
	ctx context.Context,
	name string,
	agent string,
	project string,
	directory string,
) (Session, error) {

	if strings.TrimSpace(name) == "" {
		return Session{}, fmt.Errorf("session name cannot be empty")
	}

	if strings.TrimSpace(directory) == "" {
		return Session{}, fmt.Errorf("session directory cannot be empty")
	}

	// Generate a unique AgentDeck ID.
	id, err := newID()
	if err != nil {
		return Session{}, err
	}

	now := time.Now()

	session := Session{
		ID:        id,
		Name:      name,
		Agent:     agent,
		Project:   project,
		Directory: directory,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Create the actual tmux session.
	err = m.tmuxClient.CreateSession(ctx, name, directory)
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}

	return session, nil
}

func newID() (string, error) {
	var id [16]byte

	_, err := rand.Read(id[:])
	if err != nil {
		return "", fmt.Errorf("generate session ID: %w", err)
	}

	// Set UUID version 4.
	id[6] = (id[6] & 0x0f) | 0x40

	// Set UUID variant.
	id[8] = (id[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		id[0:4],
		id[4:6],
		id[6:8],
		id[8:10],
		id[10:16],
	), nil
}
