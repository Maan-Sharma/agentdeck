# AgentDeck

\<div align="center">

\<img src="assets/agentdeck-banner.png" alt="AgentDeck — one command center for every coding agent" width="100%" />

**One command center. Every coding agent.**

A local-first workspace for launching, organizing, monitoring, and controlling multiple AI coding agents from one place.

[Vision](#vision) · [Capabilities](#planned-capabilities) · [Architecture](#architecture) · [Roadmap](#roadmap) · [Development Status](#development-status)





\


\</div>

---

> **Project status:** AgentDeck is in early development and is migrating from its initial TypeScript foundation to a Go-based architecture. The current Go implementation includes the application entry point and environment-based configuration with validation. The tmux adapter, daemon, API, TUI, web dashboard, and agent orchestration workflows are planned—not yet implemented in Go.

## Vision

AI coding CLIs are powerful, but working with several of them at once can turn terminal management into a job of its own. Developers switch between windows, lose track of sessions, miss permission prompts, and manually inspect each agent's changes.

**AgentDeck is being built to solve the coordination problem—not to replace the coding agents.**

It will provide one local command center for the tools developers already use:

- Launch multiple coding-agent CLIs in independent sessions.
- Keep each agent's task, working directory, and lifecycle visible.
- Send input and inspect terminal output without manually attaching to every session.
- Review Git changes and isolate parallel work with Git worktrees.
- Use the same underlying daemon from a terminal UI, local API, or web dashboard.

## Product principles

| Principle                 | What it means                                                                                                              |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Local-first               | Agent processes and project files run on the developer's machine. A cloud account is not required for the core workflow.   |
| Bring your own agent      | Use installed CLI tools and their supported authentication/configuration. AgentDeck does not need to proxy model requests. |
| Agent-agnostic            | Common lifecycle operations use a shared interface; provider-specific behavior belongs in optional adapters.               |
| Developer-controlled      | The developer can inspect, interact with, stop, and clean up sessions.                                                     |
| Git-aware                 | Parallel tasks should be able to use isolated worktrees and reviewable diffs.                                              |
| Honest observability      | Show only states and metrics that can be observed reliably; unknown is not the same as zero.                               |
| One core, many interfaces | TUI, API, and web UI are clients of the same daemon and domain services.                                                   |

## Who it is for

The first release is designed for **individual developers and indie hackers** who:

- Use one or more AI coding CLIs regularly.
- Want to delegate separate tasks to multiple agents.
- Are comfortable with terminals and Git.
- Prefer local control over a mandatory hosted orchestration service.
- Need a clear view of what is running and what needs their attention.

Team collaboration and remote/cloud execution are not first-release goals.

## Planned capabilities

### Core session management

- Create, list, inspect, and terminate AgentDeck-managed tmux sessions.
- Associate sessions with a project, working directory, agent command, and task label.
- Send input and capture pane output.
- Handle missing tmux, failed commands, stale sessions, and daemon shutdown cleanly.

### Agent launching

- Discover or configure installed agent CLIs.
- Launch an agent using its normal executable and user-provided arguments.
- Preserve the user's normal CLI login and configuration where the CLI supports it.
- Avoid silently changing provider settings, credentials, MCP configuration, or model options.
- Keep command construction safe: use argument arrays and avoid shell interpolation.

### Visibility and interaction

- List sessions and their last observed activity.
- Attach to a session or send input without attaching.
- Surface permission/input prompts when they can be identified reliably.
- Distinguish observed process/session facts from heuristic agent-state detection.

### Git workflow

- Inspect repository status and changed files.
- View diffs for a session's working directory.
- Create and manage optional Git worktrees for isolated parallel tasks.
- Never automatically merge or discard work without explicit user action.

### Interfaces

| Interface         | Responsibility                                           |
| ----------------- | -------------------------------------------------------- |
| Local daemon/API  | Owns session lifecycle and exposes validated operations. |
| Terminal UI (TUI) | Fast, keyboard-first daily control center.               |
| Web dashboard     | Visual overview and controls through the local daemon.   |

The interfaces must not implement their own competing session-management logic.

## Architecture

AgentDeck uses Go as its core backend, with React and TypeScript planned for the web dashboard.

```mermaid
flowchart TB
    subgraph Clients["User interfaces"]
      TUI["Terminal UI (Go)"]
      APIClient["Local API clients"]
      WEB["Web dashboard (React + TS)"]
    end

    TUI --> HTTP["Local AgentDeck daemon"]
    APIClient --> HTTP
    WEB --> HTTP

    HTTP --> APP["Application services"]
    APP --> SESS["Session manager"]
    APP --> REG["Agent registry"]
    APP --> GIT["Git manager"]
    APP --> EVENTS["Event / activity service"]

    SESS --> TMUX["tmux adapter"]
    REG --> PROCESS["Process / CLI launcher"]
    GIT --> GITCLI["Git CLI adapter"]
    EVENTS --> OUTPUT["Session output + observations"]

    TMUX --> SERVER["Private tmux server"]
    PROCESS --> CLIS["Installed coding-agent CLIs"]
    GITCLI --> REPOS["Developer repositories"]
```

### Architectural boundaries

**Daemon / transport layer**

- Starts the local service.
- Validates requests and responses.
- Binds to loopback by default.
- Exposes versioned API routes and a streaming mechanism when required.
- Does not contain tmux command construction or agent-specific business rules.

**Application layer**

- Implements use cases such as create session, send input, inspect session, and stop session.
- Coordinates session, agent, and Git services.
- Defines domain-level errors and lifecycle rules.

**Infrastructure layer**

- Wraps tmux, child processes, filesystem operations, and Git.
- Converts operating-system/tool failures into typed application errors.
- Keeps external command execution behind small, testable adapters.

**Interface layer**

- TUI and web clients call the same daemon API.
- UI code does not invoke tmux directly.
- API clients receive stable, documented response shapes.

The Go daemon will be the source of truth. All interfaces will use the same backend services instead of maintaining separate session-management logic.

## Technology stack

| Area              | Choice                                                    | Reason                                                                    |
| ----------------- | --------------------------------------------------------- | ------------------------------------------------------------------------- |
| Core runtime      | Go                                                        | Compiled, efficient, and well suited to process and system-level tooling. |
| Language          | Go                                                        | Strong standard library, concurrency support, and simple deployment.      |
| HTTP server       | Go `net/http`                                             | Start with the standard library and avoid unnecessary dependencies.       |
| Configuration     | Go standard library                                       | Environment variables, parsing, and validation.                           |
| Terminal sessions | tmux                                                      | Persistent sessions and pane control.                                     |
| Process execution | Go `os/exec`                                              | Argument-based execution without shell interpolation.                     |
| Tests             | Go `testing`                                              | Standard testing framework.                                               |
| TUI               | Bubble Tea v2                                             | Model-driven terminal interface.                                          |
| Terminal styling  | Lip Gloss v2                                              | Terminal layout and styling.                                              |
| Web UI            | React + TypeScript                                        | A separate frontend communicating with the local daemon.                  |
| Persistence       | File-based metadata initially; SQLite only when justified | Avoid premature infrastructure.                                           |

These are architectural choices, not a claim that every dependency or feature is already implemented.

## Security and reliability requirements

1. **Loopback by default:** The daemon must bind to `127.0.0.1` unless the user explicitly opts into another interface.
2. **No unauthenticated network exposure:** If non-loopback binding is ever supported, require an explicit security design and authentication.
3. **No shell interpolation:** Execute binaries with argument arrays. Validate executable paths and arguments.
4. **Credential hygiene:** Do not read, store, log, or transmit provider credentials unnecessarily.
5. **Explicit destructive actions:** Stopping sessions, deleting worktrees, and discarding changes must be deliberate operations.
6. **Bounded output:** Terminal capture and event buffers need limits to prevent unbounded memory growth.
7. **Graceful shutdown:** Stop accepting new work, clean up daemon-owned resources safely, and avoid killing unrelated user processes.
8. **Ownership:** Only manage sessions clearly marked or namespaced as AgentDeck-owned.
9. **Honest status:** Unknown, unavailable, and not-detected states must not be presented as successful or as zero.
10. **Test external boundaries:** Unit-test command construction and error mapping; use controlled integration tests for real tmux behavior.

## Roadmap

### Milestone 0 — Go foundation

- [x] Install and configure Go development environment.
- [x] Initialize Go module.
- [x] Create Go application entry point.
- [x] Define configuration structure.
- [x] Load configuration from environment variables.
- [x] Implement default configuration values.
- [x] Add port parsing and validation.
- [ ] Add automated configuration tests.
- [ ] Complete configuration validation for all fields.
- [ ] Establish initial build and release workflow.

### Milestone 1 — tmux adapter

- [ ] Define typed tmux command and session contracts.
- [ ] Implement create, list, has, send-keys, capture-pane, and kill operations.
- [ ] Handle session naming, ownership, and socket isolation.
- [ ] Add unit tests and real-tmux integration tests.

### Milestone 2 — Local daemon and API

- [ ] Implement daemon startup and graceful shutdown.
- [ ] Add health/version endpoints.
- [ ] Add validated session CRUD/action routes.
- [ ] Add request/error schemas and API tests.
- [ ] Enforce loopback binding and safe defaults.

### Milestone 3 — Real agent launching

- [ ] Define agent configuration and registry.
- [ ] Launch installed CLIs inside managed sessions.
- [ ] Support working directories, task labels, and environment overrides.
- [ ] Add lifecycle and failure handling.
- [ ] Validate behavior with at least two real installed CLIs.

### Milestone 4 — Git-aware workflows

- [ ] Inspect repository status and diffs.
- [ ] Add optional worktree creation and cleanup.
- [ ] Associate worktrees with agent sessions.
- [ ] Protect uncommitted user work.

### Milestone 5 — Terminal UI

- [ ] Session list and detail view.
- [ ] Keyboard navigation and command palette.
- [ ] Start, stop, attach, send input, and inspect output.
- [ ] Surface errors and waiting states.

### Milestone 6 — Web dashboard

- [ ] Connect to the local daemon.
- [ ] Session overview and detail views.
- [ ] Output streaming and controls.
- [ ] Clear local connection/security UX.

## Development status

AgentDeck is currently in the Go foundation stage.

The current Go implementation includes:

- `cmd/agentdeck/main.go` — application entry point.
- `internal/config/config.go` — environment-based configuration and validation.
- `go.mod` — Go module definition.

The repository also retains parts of its initial TypeScript implementation during the migration. These legacy files are not the current Go application entry point.

The daemon, API routes, session lifecycle, agent launching, TUI, and web dashboard remain planned work.

## Development

### Prerequisites

- Go 1.27.4 or later.
- Git.
- Linux or WSL for the initial development workflow.
- tmux for the planned session-management functionality.

macOS support is planned. Native Windows support is a future goal.

### Get the source

```bash
git clone https://github.com/Maan-Sharma/agentdeck.git
cd agentdeck
```

### Run the current application

```bash
go run ./cmd/agentdeck
```

### Build

```bash
go build -o agentdeck ./cmd/agentdeck
```

### Configuration

AgentDeck supports environment-based configuration.

| Variable                | Default        | Description                |
| ----------------------- | -------------- | -------------------------- |
| `AGENTDECK_PORT`        | `4100`         | Local API port             |
| `AGENTDECK_HOST`        | `127.0.0.1`    | Host address               |
| `AGENTDECK_HOME`        | `~/.agentdeck` | AgentDeck home directory   |
| `AGENTDECK_TMUX_SOCKET` | `agentdeck`    | Dedicated tmux socket name |

Example:

```bash
AGENTDECK_PORT=5000 go run ./cmd/agentdeck
```

The port must be between `1` and `65535`.

### Testing

Run all Go tests:

```bash
go test ./...
```

Run tests with detailed output:

```bash
go test -v ./...
```

Format Go source files:

```bash
gofmt -w .
```

## Contributing

AgentDeck is being developed in the open. Before contributing:

1. Read the product principles and roadmap.
2. Open an issue to discuss significant design changes.
3. Keep infrastructure adapters separate from application logic.
4. Add tests for new behavior and failure cases.
5. Do not introduce provider-specific assumptions into the shared session model.

Contribution guidelines and licensing will be added before the first public release.

## Project links

- Repository: [https://github.com/Maan-Sharma/agentdeck](https://github.com/Maan-Sharma/agentdeck)
- Issues: [https://github.com/Maan-Sharma/agentdeck/issues](https://github.com/Maan-Sharma/agentdeck/issues)

---

\<div align="center">   \<sub>Built for developers who want to orchestrate their tools, not babysit their terminals.\</sub> \</div>
