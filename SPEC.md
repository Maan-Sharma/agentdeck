# AgentDeck — Product Requirements & Technical Specification

**Status:** Proposed / pre-implementation  
**Product direction:** Local-first  
**Primary user:** Individual developers  
**Interfaces:** TUI + local API + web dashboard  
**Repository:** https://github.com/Maan-Sharma/agentdeck

---

## 1. Executive summary

AgentDeck is a local-first AI coding agent orchestration platform. It gives an individual developer one command center to launch, organize, inspect, interact with, and stop multiple installed AI coding-agent CLIs.

AgentDeck does not build or host its own language model. It orchestrates the developer's existing tools, credentials, repositories, and local environment.

The system has one local daemon and three clients:

- Terminal UI (TUI)
- Local HTTP API
- Web dashboard

All clients use the same application services and session model.

## 2. Product goals

### Primary goals

1. Launch multiple installed coding-agent CLIs in managed terminal sessions.
2. Provide a unified view of all managed sessions.
3. Send input and capture output without requiring terminal attachment.
4. Associate each session with a project, working directory, and task.
5. Provide safe lifecycle operations: create, inspect, stop, and recover.
6. Make Git changes inspectable and support optional isolated worktrees.
7. Expose a stable local API for the TUI, web UI, and future integrations.

### Non-goals for the first release

- Hosting or training LLMs.
- Proxying model API traffic.
- Replacing the authentication or configuration of agent CLIs.
- Mandatory cloud accounts or remote execution.
- Multi-user collaboration and enterprise administration.
- Automatic merging, committing, or discarding of agent changes.
- Claiming universal detection of agent-internal states.

## 3. User personas and primary jobs

### Individual developer

Needs to run parallel tasks without juggling terminal windows.

Jobs:
- Start an agent for a task.
- See which sessions exist and where they run.
- Inspect recent output.
- Answer an agent prompt.
- Stop a failed or completed session.
- Review code changes.

### AI-native indie hacker

Needs to coordinate implementation, tests, debugging, and review.

Jobs:
- Assign separate tasks to separate agents.
- Avoid agents colliding in the same working tree.
- Compare changes.
- Keep a record of active and completed sessions.

## 4. Core user journeys

### Journey A — Start an agent

1. User selects a project directory.
2. User chooses a configured agent executable.
3. User supplies task context and optional arguments.
4. AgentDeck validates the request.
5. Session manager creates an owned tmux session.
6. Process adapter starts the CLI in the session.
7. AgentDeck returns a session ID and initial observed status.
8. TUI and web clients show the new session.

Acceptance criteria:
- Invalid directories and unknown agent configurations fail clearly.
- Commands are passed as executable + argument array, not shell-concatenated strings.
- Session metadata records the project, working directory, agent identity, and creation time.
- Failure during startup does not leave an untracked session.

### Journey B — Monitor and interact

1. User selects a session.
2. AgentDeck retrieves session metadata and bounded recent output.
3. User can send input or attach to the tmux session.
4. New activity becomes visible to clients.
5. Errors and unavailable output are represented explicitly.

Acceptance criteria:
- Output capture has configurable bounds.
- A send-input operation targets only the selected owned session.
- API clients can distinguish not-found, stopped, and unavailable sessions.
- Agent state is not inferred beyond the evidence available.

### Journey C — Stop a session

1. User requests stop.
2. AgentDeck verifies session ownership.
3. The session/process is stopped according to documented semantics.
4. Metadata is updated.
5. Clients receive the resulting state.

Acceptance criteria:
- AgentDeck never kills an unrelated tmux session by name collision.
- Stop behavior and escalation are explicit.
- Cleanup failures are surfaced and logged.

### Journey D — Review changes

1. User selects a session.
2. AgentDeck identifies its working directory or assigned worktree.
3. Git status and diff are retrieved.
4. User reviews changed files and patch content.
5. Any merge, commit, reset, or discard remains an explicit user action.

Acceptance criteria:
- Read-only review is the default.
- Uncommitted user work is never silently discarded.
- Diff output is bounded/paginated for large changes.

## 5. Functional requirements

### FR-1 Configuration

- Read configuration from environment variables.
- Validate values at startup.
- Provide documented defaults.
- Current defaults: port `4100`, host `127.0.0.1`, home `~/.agentdeck`, tmux socket `agentdeck`.
- Support `AGENTDECK_PORT`, `AGENTDECK_HOST`, `AGENTDECK_HOME`, and `AGENTDECK_TMUX_SOCKET`.
- Never silently bind to a public interface.

### FR-2 tmux adapter

Required operations:
- `version()`
- `createSession()`
- `listSessions()`
- `hasSession()`
- `sendKeys()`
- `capturePane()`
- `killSession()`

Requirements:
- Every command uses the configured private socket.
- All arguments are passed safely without shell parsing.
- stderr and exit failures are normalized into typed errors.
- Missing tmux has an actionable error message.
- Session names are generated/validated to avoid collisions.
- Integration tests use an isolated test socket and clean up resources.

### FR-3 Session domain

Proposed session fields:
- `id`
- `name`
- `projectPath`
- `workingDirectory`
- `agentId`
- `task`
- `tmuxSessionName`
- `createdAt`
- `startedAt`
- `endedAt`
- `lifecycleStatus`
- `lastActivityAt`
- `exitCode` (when observable)
- `metadata`

Keep lifecycle status separate from inferred agent interaction state.

Suggested lifecycle states:
- `creating`
- `running`
- `stopping`
- `stopped`
- `failed`
- `unknown`

Suggested interaction observations:
- `none`
- `input-detected`
- `permission-prompt-detected`
- `completion-suspected`
- `unknown`

Interaction observations must include source/confidence or be clearly marked heuristic. They must not be treated as authoritative lifecycle facts.

### FR-4 Agent registry

An agent configuration should describe:
- Stable agent ID.
- Display name.
- Executable name/path.
- Default arguments.
- Optional environment overrides.
- Capabilities supported by the adapter.
- Optional provider-specific detector.

The initial implementation should support generic executable launching. Provider-specific adapters should be added only where a real integration requires them.

### FR-5 Daemon/API

Initial endpoints (proposed; exact version prefix to be finalized):
- `GET /health`
- `GET /api/v1/version`
- `GET /api/v1/sessions`
- `POST /api/v1/sessions`
- `GET /api/v1/sessions/:id`
- `POST /api/v1/sessions/:id/input`
- `GET /api/v1/sessions/:id/output`
- `POST /api/v1/sessions/:id/stop`

Requirements:
- Validate every input and output.
- Use consistent error envelopes.
- Return stable session IDs, not raw tmux names as public identity.
- Bind to loopback by default.
- Add an event stream (SSE or WebSocket) only after polling and event requirements are understood.
- Do not expose arbitrary command execution as a general-purpose API.

### FR-6 Git manager

- Detect whether a directory is a Git repository.
- Read status, changed files, and diffs.
- Create and list worktrees.
- Associate worktrees with sessions.
- Remove only worktrees created/managed by AgentDeck, with explicit confirmation and safety checks.

### FR-7 TUI

- Show sessions and lifecycle status.
- Support keyboard navigation.
- Start, inspect, attach, send input, stop, and review diffs.
- Show errors and empty states.
- TUI is a client of the local API; it does not call tmux directly.

### FR-8 Web dashboard

- Connect only to the local daemon by default.
- Show sessions, project, agent, task, status, and activity.
- Stream or refresh output.
- Provide controls matching the API's safe operations.
- Clearly explain connection and permission failures.

## 6. Non-functional requirements

### Security
- Loopback binding by default.
- No unauthenticated remote exposure.
- No shell interpolation for executable calls.
- Validate executable, arguments, paths, and session IDs.
- Do not log secrets or full sensitive environment variables.
- Avoid returning environment variables through APIs.
- Require explicit confirmation for destructive Git operations.

### Reliability
- Graceful daemon shutdown.
- Detect stale/missing tmux sessions.
- Avoid orphaned metadata and untracked sessions.
- Bound captured output and in-memory event buffers.
- Handle tmux server restarts and daemon restarts.
- Never manage sessions not owned by AgentDeck.

### Performance
- Session list should not require capturing full pane history.
- Output capture must be bounded.
- API operations should avoid blocking the event loop with large synchronous work.
- Expensive Git diff operations should be bounded or paginated.

### Portability
- Initial target: Linux and WSL.
- macOS support planned.
- Windows-native support is not part of the first milestone; WSL is the initial Windows path.

## 7. Architecture

### Layered design

1. **Transport:** Fastify routes, request schemas, response schemas, health and version.
2. **Application:** Use cases and orchestration services.
3. **Domain:** Session, agent configuration, lifecycle rules, typed errors and contracts.
4. **Infrastructure:** tmux, process, filesystem, Git and persistence adapters.
5. **Clients:** TUI, API consumers and web dashboard.

### Proposed dependency direction

Clients → Transport/API → Application services → Domain contracts ← Infrastructure adapters

The domain/application layers must not import Fastify or call tmux directly.

### Proposed source layout (evolve incrementally)

```text
src/
  index.ts
  config.ts
  server/
    app.ts
    routes/
      health.ts
      sessions.ts
  domain/
    session.ts
    agent.ts
    errors.ts
  application/
    session-service.ts
    agent-service.ts
  infrastructure/
    tmux/
      tmux.ts
      tmux-errors.ts
    process/
      process-runner.ts
    git/
      git.ts
  agents/
    registry.ts
    generic-cli.ts
  storage/
    session-store.ts

test/
  unit/
  integration/
```

Do not create every directory in advance. Introduce modules when a milestone requires them.

## 8. Data and persistence strategy

Start with the simplest reliable design:
- Runtime session state can be reconstructed from AgentDeck-owned tmux sessions where possible.
- Persist only metadata needed across daemon restarts.
- Store files under the configured AgentDeck home directory.
- Use atomic writes and versioned metadata.
- Evaluate SQLite when query, concurrency, history, or consistency requirements justify it.

Do not add a database merely because the product may need one later.

## 9. Testing strategy

### Unit tests
- Config parsing and invalid values.
- tmux argument construction.
- Error normalization.
- Session naming and ownership.
- Domain lifecycle transitions.
- API schema validation.

### Integration tests
- Real tmux server using a dedicated test socket.
- Create/list/send/capture/kill lifecycle.
- Missing tmux behavior.
- Daemon startup and shutdown.
- Generic CLI launch using a harmless test executable.
- Git worktree creation and cleanup in temporary repositories.

### Manual acceptance
- Start two installed agent CLIs in separate sessions.
- Confirm each runs in the intended directory.
- Send input to one without disturbing the other.
- Inspect bounded output.
- Stop one session and verify the other remains active.
- Restart daemon and verify expected recovery behavior.

## 10. Milestone plan and exit criteria

| Milestone | Deliverable | Exit criteria |
|---|---|---|
| M0 | Project foundation | Config, typecheck, tests and build verified. |
| M1 | tmux adapter | Session lifecycle operations covered by unit + integration tests. |
| M2 | Local daemon/API | Health and session endpoints work; loopback security verified. |
| M3 | Agent launching | Two real installed CLIs launch and can be controlled. |
| M4 | Git integration | Read-only diff review and safe worktree operations work. |
| M5 | TUI | Core daily workflows usable from keyboard. |
| M6 | Web dashboard | Browser can monitor/control sessions through daemon. |
| M7 | Hardening | Recovery, docs, packaging, security and release checks. |

## 11. Decisions to defer

- Exact TUI library and visual design.
- Exact web frontend framework.
- SQLite vs versioned JSON metadata.
- SSE vs WebSocket.
- Provider-specific prompt/permission detection.
- Plugin/extension API.
- Remote access and team collaboration.
- Windows-native support.

These decisions should be made when a concrete use case or technical constraint requires them.

## 12. First implementation task

The first task after approving this specification is **Milestone 1: complete the tmux adapter**.

Implement and test one operation at a time:
1. Define session and command contracts.
2. Add `createSession()`.
3. Add `listSessions()` and `hasSession()`.
4. Add `sendKeys()` and `capturePane()`.
5. Add `killSession()`.
6. Add ownership, collision, cleanup, and error tests.

Only after the adapter is reliable should we build the daemon routes on top of it.
