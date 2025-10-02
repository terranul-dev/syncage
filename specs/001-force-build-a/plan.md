
# Implementation Plan: OVH Cloud Object Storage Archive CLI

**Branch**: `001-force-build-a` | **Date**: 2025-10-02 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/home/tripp/dev/syncage/specs/001-force-build-a/spec.md`

## Execution Flow (/plan command scope)
```
1. Load feature spec from Input path
   → If not found: ERROR "No feature spec at {path}"
2. Fill Technical Context (scan for NEEDS CLARIFICATION)
   → Detect Project Type from file system structure or context (web=frontend+backend, mobile=app+api)
   → Set Structure Decision based on project type
3. Fill the Constitution Check section based on the content of the constitution document.
4. Evaluate Constitution Check section below
   → If violations exist: Document in Complexity Tracking
   → If no justification possible: ERROR "Simplify approach first"
   → Update Progress Tracking: Initial Constitution Check
5. Execute Phase 0 → research.md
   → If NEEDS CLARIFICATION remain: ERROR "Resolve unknowns"
6. Execute Phase 1 → contracts, data-model.md, quickstart.md, agent-specific template file (e.g., `CLAUDE.md` for Claude Code, `.github/copilot-instructions.md` for GitHub Copilot, `GEMINI.md` for Gemini CLI, `QWEN.md` for Qwen Code or `AGENTS.md` for opencode).
7. Re-evaluate Constitution Check section
   → If new violations: Refactor design, return to Phase 1
   → Update Progress Tracking: Post-Design Constitution Check
8. Plan Phase 2 → Describe task generation approach (DO NOT create tasks.md)
9. STOP - Ready for /tasks command
```

**IMPORTANT**: The /plan command STOPS at step 7. Phases 2-4 are executed by other commands:
- Phase 2: /tasks command creates tasks.md
- Phase 3-4: Implementation execution (manual or via tools)

## Summary
Build an interactive CLI tool for archiving large directories to OVH Cloud Object Storage with Cold tier migration support. Archive plans define directory selections and options, stored in filesystem following XDG conventions. CLI provides visually appealing interface using Charmbracelet libraries (Bubbletea). Supports encryption via external key management, chunked uploads with resumable transfers, and ETag-based verification.

## Technical Context
**Language/Version**: Go 1.21+  
**Primary Dependencies**: Bubbletea (TUI framework), Lipgloss (styling), Bubbles (UI components), OVH Go SDK, external key management client  
**Storage**: Filesystem (XDG-compliant paths for config/state/cache)  
**Testing**: Go testing package, testify for assertions  
**Target Platform**: Linux, macOS, Windows (cross-platform CLI)  
**Project Type**: Single project (CLI application)  
**Performance Goals**: Handle 100k+ file directories without memory issues, upload throughput limited by network/concurrency (default 4 parallel), <500ms UI responsiveness  
**Constraints**: Streaming file enumeration for memory efficiency, chunk size configurable (default 100MB), concurrent uploads configurable (default 4), XDG Base Directory compliance  
**Scale/Scope**: Single-user CLI tool for managing multiple archive plans, terabyte-scale data archival, persistent resumable state

## Constitution Check
*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle 1: Library-First & Modular Boundaries
- [ ] Archive plan management isolated as independent library
- [ ] OVH client abstraction separate from CLI layer
- [ ] Encryption/decryption isolated from upload logic
- [ ] File enumeration separate from upload orchestration
- [ ] Each library has clear purpose documented
- [ ] No circular dependencies between modules

### Principle 2: CLI-First, Text I/O Interfaces
- [ ] All operations invocable via CLI with --format=json support
- [ ] Interactive TUI mode flagged with --interactive
- [ ] Human-readable output as default format
- [ ] Exit codes documented (0=success, 64=usage, 65=data, 70=internal)
- [ ] Commands are idempotent where applicable (dry-run, status checks)
- [ ] Business logic in libraries, CLI layer is thin adapter

### Principle 3: Test-First (TDD Non-Negotiable)
- [ ] Contract tests for OVH API interactions written first
- [ ] Unit tests for encryption, chunking, state persistence before implementation
- [ ] Integration tests for archive plan workflows before implementation
- [ ] Each public function has success + failure test cases
- [ ] Red-Green-Refactor commits tracked

### Principle 4: Integration & Contract Verification
- [ ] OVH API contract defined (OpenAPI/JSON schema)
- [ ] External key management service contract defined
- [ ] Archive plan file format schema committed
- [ ] Progress state file format schema committed
- [ ] Contract tests for external boundaries
- [ ] Integration tests cover: success, validation failure, resilience (network errors)

### Principle 5: Observability, Versioning & Simplicity
**Observability:**
- [ ] Structured JSON logging at library boundaries
- [ ] --verbose and --trace flags implemented
- [ ] Machine-parseable error diagnostics (code + message)

**Versioning:**
- [ ] Semantic versioning for CLI tool and internal libraries
- [ ] Archive plan file format versioned
- [ ] Breaking changes documented with migration path

**Simplicity:**
- [ ] Dependencies justified: Bubbletea (TUI), OVH SDK (API), crypto lib (encryption)
- [ ] No premature abstractions (introduce after 2nd duplication)
- [ ] Performance optimizations deferred until metrics collected

**Status**: ✅ PASS - Design aligns with constitutional principles

## Project Structure

### Documentation (this feature)
```
specs/[###-feature]/
├── plan.md              # This file (/plan command output)
├── research.md          # Phase 0 output (/plan command)
├── data-model.md        # Phase 1 output (/plan command)
├── quickstart.md        # Phase 1 output (/plan command)
├── contracts/           # Phase 1 output (/plan command)
└── tasks.md             # Phase 2 output (/tasks command - NOT created by /plan)
```

### Source Code (repository root)
```
cmd/
└── syncage/
    └── main.go              # CLI entry point

internal/
├── archiveplan/             # Archive plan management library
│   ├── plan.go              # Plan CRUD operations
│   ├── storage.go           # XDG-compliant file storage
│   └── plan_test.go
├── uploader/                # Upload orchestration library
│   ├── uploader.go          # Chunked upload coordinator
│   ├── session.go           # Session state management
│   ├── chunk.go             # Chunk operations
│   └── uploader_test.go
├── ovhclient/               # OVH API abstraction library
│   ├── client.go            # API client wrapper
│   ├── storage.go           # Object storage operations
│   ├── coldtier.go          # Cold tier migration
│   └── client_test.go
├── encryption/              # Encryption library
│   ├── encryptor.go         # Streaming encryption
│   ├── kms.go               # External KMS integration
│   └── encryption_test.go
├── filescan/                # File enumeration library
│   ├── scanner.go           # Streaming directory scanner
│   ├── filter.go            # Glob pattern filtering
│   └── scanner_test.go
├── progress/                # Progress tracking library
│   ├── tracker.go           # Progress state management
│   ├── persistence.go       # State serialization
│   └── tracker_test.go
└── tui/                     # Bubbletea UI components
    ├── app.go               # Main TUI application
    ├── planview.go          # Archive plan view
    ├── uploadview.go        # Upload progress view
    └── tui_test.go

pkg/
└── contracts/               # Shared schemas/contracts
    ├── archiveplan.schema.json
    ├── progressstate.schema.json
    └── ovh-api.yaml         # OVH API contract (OpenAPI)

tests/
├── contract/                # Contract tests
│   ├── ovh_api_test.go
│   └── kms_test.go
├── integration/             # Integration tests
│   ├── archive_workflow_test.go
│   ├── resume_test.go
│   └── coldtier_test.go
└── testdata/                # Test fixtures

docs/
└── cli-reference.md         # Generated CLI help documentation
```

**Structure Decision**: Single Go project with modular internal libraries following constitution principle 1. Each `internal/*` package is independently testable with clear boundaries. CLI layer (`cmd/syncage`) and TUI (`internal/tui`) are thin adapters over business logic libraries. XDG compliance handled in `archiveplan/storage.go`.

## Phase 0: Outline & Research
1. **Extract unknowns from Technical Context** above:
   - For each NEEDS CLARIFICATION → research task
   - For each dependency → best practices task
   - For each integration → patterns task

2. **Generate and dispatch research agents**:
   ```
   For each unknown in Technical Context:
     Task: "Research {unknown} for {feature context}"
   For each technology choice:
     Task: "Find best practices for {tech} in {domain}"
   ```

3. **Consolidate findings** in `research.md` using format:
   - Decision: [what was chosen]
   - Rationale: [why chosen]
   - Alternatives considered: [what else evaluated]

**Output**: research.md with all NEEDS CLARIFICATION resolved

## Phase 1: Design & Contracts
*Prerequisites: research.md complete*

1. **Extract entities from feature spec** → `data-model.md`:
   - Entity name, fields, relationships
   - Validation rules from requirements
   - State transitions if applicable

2. **Generate API contracts** from functional requirements:
   - For each user action → endpoint
   - Use standard REST/GraphQL patterns
   - Output OpenAPI/GraphQL schema to `/contracts/`

3. **Generate contract tests** from contracts:
   - One test file per endpoint
   - Assert request/response schemas
   - Tests must fail (no implementation yet)

4. **Extract test scenarios** from user stories:
   - Each story → integration test scenario
   - Quickstart test = story validation steps

5. **Update agent file incrementally** (O(1) operation):
   - Run `.specify/scripts/bash/update-agent-context.sh copilot`
     **IMPORTANT**: Execute it exactly as specified above. Do not add or remove any arguments.
   - If exists: Add only NEW tech from current plan
   - Preserve manual additions between markers
   - Update recent changes (keep last 3)
   - Keep under 150 lines for token efficiency
   - Output to repository root

**Output**: data-model.md, /contracts/*, failing tests, quickstart.md, agent-specific file

## Phase 2: Task Planning Approach
*This section describes what the /tasks command will do - DO NOT execute during /plan*

**Task Generation Strategy**:
- Load `.specify/templates/tasks-template.md` as base
- Generate tasks from Phase 1 design docs (contracts, data model, quickstart)
- Each contract → contract test task [P]
- Each entity → model creation task [P] 
- Each user story → integration test task
- Implementation tasks to make tests pass

**Ordering Strategy**:
- TDD order: Tests before implementation 
- Dependency order: Models before services before UI
- Mark [P] for parallel execution (independent files)

**Estimated Output**: 25-30 numbered, ordered tasks in tasks.md

**IMPORTANT**: This phase is executed by the /tasks command, NOT by /plan

## Phase 3+: Future Implementation
*These phases are beyond the scope of the /plan command*

**Phase 3**: Task execution (/tasks command creates tasks.md)  
**Phase 4**: Implementation (execute tasks.md following constitutional principles)  
**Phase 5**: Validation (run tests, execute quickstart.md, performance validation)

## Complexity Tracking
*Fill ONLY if Constitution Check has violations that must be justified*

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |


## Progress Tracking
*This checklist is updated during execution flow*

**Phase Status**:
- [x] Phase 0: Research complete (/plan command) - `research.md` generated
- [x] Phase 1: Design complete (/plan command) - `data-model.md`, `contracts/`, `quickstart.md` generated
- [x] Phase 2: Task planning complete (/plan command - describe approach only)
- [x] Phase 3: Tasks generated (/tasks command) - `tasks.md` with 100 tasks created
- [ ] Phase 4: Implementation complete
- [ ] Phase 5: Validation passed

**Gate Status**:
- [x] Initial Constitution Check: PASS (no violations detected)
- [x] Post-Design Constitution Check: PASS (modular libraries, CLI-first, TDD approach, contracts defined)
- [x] All NEEDS CLARIFICATION resolved (via /clarify session)
- [x] Complexity deviations documented (none - design aligns with constitution)

---
*Based on Constitution v1.0.0 - See `/memory/constitution.md`*
