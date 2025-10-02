````markdown
# Tasks: OVH Cloud Object Storage Archive CLI

**Input**: Design documents from `/home/tripp/dev/syncage/specs/001-force-build-a/`
**Prerequisites**: plan.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅, quickstart.md ✅

## Execution Flow (main)
```
1. Load plan.md from feature directory
   → If not found: ERROR "No implementation plan found"
   → Extract: tech stack, libraries, structure
2. Load optional design documents:
   → data-model.md: Extract entities → model tasks
   → contracts/: Each file → contract test task
   → research.md: Extract decisions → setup tasks
3. Generate tasks by category:
   → Setup: project init, dependencies, linting
   → Tests: contract tests, integration tests
   → Core: models, services, CLI commands
   → Integration: DB, middleware, logging
   → Polish: unit tests, performance, docs
4. Apply task rules:
   → Different files = mark [P] for parallel
   → Same file = sequential (no [P])
   → Tests before implementation (TDD)
5. Number tasks sequentially (T001, T002...)
6. Generate dependency graph
7. Create parallel execution examples
8. Validate task completeness:
   → All contracts have tests? ✅
   → All entities have models? ✅
   → All endpoints implemented? ✅
9. Return: SUCCESS (tasks ready for execution)
```

---

## Path Conventions
**Single Go project** (from plan.md):
- Source: `cmd/syncage/`, `internal/*/`, `pkg/contracts/`
- Tests: `tests/contract/`, `tests/integration/`, `*_test.go`

---

## Phase 3.1: Setup & Project Structure
- [X] **T001** Initialize Go module with `go mod init github.com/yourusername/syncage` at repository root
- [X] **T002** [P] Create directory structure per plan.md: `cmd/syncage/`, `internal/{archiveplan,uploader,ovhclient,encryption,filescan,progress,tui}/`, `pkg/contracts/`, `tests/{contract,integration,testdata}/`, `docs/`
- [X] **T003** [P] Install core dependencies: `go get github.com/charmbracelet/bubbletea github.com/charmbracelet/lipgloss github.com/charmbracelet/bubbles github.com/aws/aws-sdk-go-v2 github.com/ovh/go-ovh github.com/hashicorp/vault/api github.com/adrg/xdg github.com/spf13/cobra github.com/spf13/viper github.com/stretchr/testify`
- [X] **T004** [P] Configure golangci-lint with `.golangci.yml`: enable gofmt, govet, errcheck, staticcheck, gosec
- [X] **T005** [P] Create Makefile with targets: `build`, `test`, `lint`, `run`, `clean`
- [X] **T006** [P] Copy JSON schemas from `specs/001-force-build-a/contracts/` to `pkg/contracts/`

---

## Phase 3.2: Tests First (TDD) ⚠️ MUST COMPLETE BEFORE 3.3
**CRITICAL: These tests MUST be written and MUST FAIL before ANY implementation**

### Contract Tests [P] - All Parallel
- [X] **T007** [P] Contract test for OVH S3 ListObjects operation in `tests/contract/ovh_list_test.go`
- [X] **T008** [P] Contract test for OVH S3 PutObject (single-part upload) in `tests/contract/ovh_put_test.go`
- [X] **T009** [P] Contract test for OVH S3 InitiateMultipartUpload in `tests/contract/ovh_multipart_init_test.go`
- [X] **T010** [P] Contract test for OVH S3 UploadPart in `tests/contract/ovh_upload_part_test.go`
- [X] **T011** [P] Contract test for OVH S3 CompleteMultipartUpload in `tests/contract/ovh_complete_multipart_test.go`
- [X] **T012** [P] Contract test for OVH S3 HeadObject (ETag verification) in `tests/contract/ovh_head_test.go`
- [X] **T013** [P] Contract test for OVH Cold Tier migration in `tests/contract/ovh_coldtier_test.go`
- [X] **T014** [P] Contract test for Vault KMS key retrieval in `tests/contract/kms_vault_test.go`

### Integration Tests [P] - All Parallel (from quickstart.md)
- [ ] **T015** [P] Integration test: Create and execute archive plan workflow in `tests/integration/archive_workflow_test.go`
- [ ] **T016** [P] Integration test: Resumable upload after interruption in `tests/integration/resume_test.go`
- [ ] **T017** [P] Integration test: Cold tier migration (copy and move modes) in `tests/integration/coldtier_test.go`
- [ ] **T018** [P] Integration test: Encryption with external KMS in `tests/integration/encryption_test.go`
- [ ] **T019** [P] Integration test: Selective archival with glob filters in `tests/integration/filtering_test.go`
- [ ] **T020** [P] Integration test: Graceful cancellation with state preservation in `tests/integration/cancellation_test.go`
- [ ] **T021** [P] Integration test: Error handling with retry and backoff in `tests/integration/error_retry_test.go`
- [ ] **T022** [P] Integration test: CLI non-interactive JSON output mode in `tests/integration/cli_json_test.go`

---

## Phase 3.3: Core Implementation (ONLY after tests are failing)

### Data Models [P] - All Parallel (from data-model.md: 10 entities)
- [ ] **T023** [P] ArchivePlan model with validation in `internal/archiveplan/plan.go`
- [ ] **T024** [P] SourceDirectory model with glob pattern validation in `internal/archiveplan/sourcedir.go`
- [ ] **T025** [P] OVHDestination model with region validation in `internal/archiveplan/destination.go`
- [ ] **T026** [P] ArchiveOptions model with constraint validation in `internal/archiveplan/options.go`
- [ ] **T027** [P] UploadSession model with state transitions in `internal/uploader/session.go`
- [ ] **T028** [P] FileEntry model with chunk tracking in `internal/uploader/fileentry.go`
- [ ] **T029** [P] UploadChunk model with retry logic in `internal/uploader/chunk.go`
- [ ] **T030** [P] UploadManifest model with JSON serialization in `internal/uploader/manifest.go`
- [ ] **T031** [P] SessionError model with error codes in `internal/uploader/error.go`
- [ ] **T032** [P] ColdTierMigration model with operation tracking in `internal/ovhclient/migration.go`

### Storage Layer (XDG-compliant persistence)
- [ ] **T033** Archive plan CRUD operations with XDG paths in `internal/archiveplan/storage.go` (depends on T023-T026)
- [ ] **T034** Upload session state persistence with atomic writes in `internal/progress/persistence.go` (depends on T027-T031)
- [ ] **T035** NDJSON streaming for large file entry lists in `internal/progress/ndjson.go` (depends on T034)
- [ ] **T036** Manifest generation and storage in `internal/uploader/manifest_writer.go` (depends on T030)

### OVH Client Library
- [ ] **T037** [P] OVH S3 client wrapper with AWS SDK v2 configuration in `internal/ovhclient/client.go`
- [ ] **T038** Single-part upload with metadata preservation in `internal/ovhclient/upload_single.go` (depends on T037)
- [ ] **T039** Multipart upload initialization in `internal/ovhclient/multipart_init.go` (depends on T037)
- [ ] **T040** Chunk upload with part ETags in `internal/ovhclient/multipart_upload.go` (depends on T037)
- [ ] **T041** Multipart upload completion with ETag verification in `internal/ovhclient/multipart_complete.go` (depends on T037)
- [ ] **T042** Cold tier migration operations (copy/move) in `internal/ovhclient/coldtier.go` (depends on T037)
- [ ] **T043** Object metadata HEAD requests for ETag retrieval in `internal/ovhclient/metadata.go` (depends on T037)

### Encryption Library
- [ ] **T044** [P] KMS client interface definition in `internal/encryption/kms.go`
- [ ] **T045** Vault KMS client implementation in `internal/encryption/kms_vault.go` (depends on T044)
- [ ] **T046** AES-256-GCM streaming encryptor in `internal/encryption/encryptor.go` (depends on T044)
- [ ] **T047** Encryption metadata serialization for object storage in `internal/encryption/metadata.go` (depends on T046)

### File Scanning Library
- [ ] **T048** [P] Streaming directory scanner with memory efficiency in `internal/filescan/scanner.go`
- [ ] **T049** Glob pattern filter engine in `internal/filescan/filter.go` (depends on T048)
- [ ] **T050** File metadata extraction (timestamps, size) in `internal/filescan/metadata.go` (depends on T048)

### Upload Orchestration
- [ ] **T051** Upload coordinator with session management in `internal/uploader/uploader.go` (depends on T027-T029, T034, T037-T043)
- [ ] **T052** Chunking logic for files exceeding threshold in `internal/uploader/chunker.go` (depends on T051)
- [ ] **T053** Worker pool with semaphore for concurrent uploads in `internal/uploader/workers.go` (depends on T051)
- [ ] **T054** Resumption logic with checkpoint detection in `internal/uploader/resume.go` (depends on T051, T034)
- [ ] **T055** ETag verification after upload completion in `internal/uploader/verify.go` (depends on T051, T043)
- [ ] **T056** Progress tracking with real-time updates in `internal/progress/tracker.go` (depends on T051)

### CLI Commands (Cobra framework)
- [ ] **T057** [P] Root CLI command setup with Cobra in `cmd/syncage/main.go`. Implement exit code constants (0=success, 64=usage error, 65=data error, 70=internal error) per constitution.md
- [ ] **T058** `plan create` command (interactive TUI mode) in `cmd/syncage/cmd_plan_create.go` (depends on T057, T033)
- [ ] **T059** `plan list` command with JSON output in `cmd/syncage/cmd_plan_list.go` (depends on T057, T033)
- [ ] **T060** `plan show` command with object listing in `cmd/syncage/cmd_plan_show.go` (depends on T057, T033)
- [ ] **T061** `sync` command (starts upload session) in `cmd/syncage/cmd_sync.go` (depends on T057, T051)
- [ ] **T062** `resume` command for interrupted sessions in `cmd/syncage/cmd_resume.go` (depends on T057, T054)
- [ ] **T063** `status` command for session progress in `cmd/syncage/cmd_status.go` (depends on T057, T056)
- [ ] **T064** `coldtier copy` command in `cmd/syncage/cmd_coldtier_copy.go` (depends on T057, T042)
- [ ] **T065** `coldtier move` command in `cmd/syncage/cmd_coldtier_move.go` (depends on T057, T042)
- [ ] **T066** `coldtier status` command in `cmd/syncage/cmd_coldtier_status.go` (depends on T057, T032)

### TUI Components (Bubbletea)
- [ ] **T067** Main TUI application model with Bubbletea in `internal/tui/app.go`
- [ ] **T068** Archive plan creation view with form inputs in `internal/tui/planview.go` (depends on T067)
- [ ] **T069** Upload progress view with real-time bars in `internal/tui/uploadview.go` (depends on T067, T056)
- [ ] **T070** Lipgloss styling for visual appeal in `internal/tui/styles.go` (depends on T067)

---

## Phase 3.4: Integration & Infrastructure

### Configuration & Logging
- [ ] **T071** Viper configuration loading (env vars, config files) in `internal/config/config.go`
- [ ] **T072** Structured logging with slog (JSON handler) in `internal/logging/logger.go`
- [ ] **T073** Log level control (--verbose, --trace flags) in `internal/logging/levels.go` (depends on T072)

### Error Handling
- [ ] **T074** Error code constants and machine-readable diagnostics in `internal/errors/codes.go`
- [ ] **T075** Retry logic with exponential backoff in `internal/errors/retry.go` (depends on T074)
- [ ] **T076** Graceful shutdown handler for SIGINT/SIGTERM in `cmd/syncage/shutdown.go`

### Validation
- [ ] **T077** Input validation for archive plans (paths, patterns, regions) in `internal/validation/plan.go`
- [ ] **T078** Session state validation and corruption detection in `internal/validation/session.go`

---

## Phase 3.5: Polish & Documentation

### Unit Tests [P] - All Parallel
- [ ] **T079** [P] Unit tests for glob pattern filtering in `internal/filescan/filter_test.go`
- [ ] **T080** [P] Unit tests for chunking logic in `internal/uploader/chunker_test.go`
- [ ] **T081** [P] Unit tests for encryption metadata in `internal/encryption/metadata_test.go`
- [ ] **T082** [P] Unit tests for retry logic in `internal/errors/retry_test.go`
- [ ] **T083** [P] Unit tests for state transitions in `internal/uploader/session_test.go`
- [ ] **T084** [P] Unit tests for XDG path resolution in `internal/archiveplan/storage_test.go`
- [ ] **T085** [P] Unit tests for ETag verification in `internal/uploader/verify_test.go`
- [ ] **T086** [P] Unit tests for validation rules in `internal/validation/plan_test.go`

### Performance & Benchmarks
- [ ] **T087** Benchmark: File enumeration speed (100k files) in `tests/integration/bench_scan_test.go`
- [ ] **T088** Benchmark: Upload throughput with concurrent workers in `tests/integration/bench_upload_test.go`
- [ ] **T089** Benchmark: Session state persistence (JSON vs NDJSON) in `tests/integration/bench_state_test.go`
- [ ] **T090** Memory profiling for large directory handling in `tests/integration/profile_memory_test.go`

### Documentation
- [ ] **T091** [P] Generate CLI reference documentation with Cobra in `docs/cli-reference.md`
- [ ] **T092** [P] Write README.md with installation, quickstart, examples at repository root
- [ ] **T093** [P] Write CONTRIBUTING.md with development setup and TDD workflow at repository root
- [ ] **T094** [P] Add inline godoc comments to all exported functions

### Code Quality
- [ ] **T095** Run golangci-lint and fix all issues across codebase
- [ ] **T096** Remove code duplication (DRY violations identified during implementation)
- [ ] **T097** Verify 100% test coverage for critical paths (encryption, chunking, state persistence)

### Final Validation
- [ ] **T098** Execute all quickstart.md test scenarios end-to-end
- [ ] **T099** Validate performance targets from plan.md with explicit checklist:
  - [ ] File enumeration <1s for 10,000 files
  - [ ] UI responsiveness <500ms per frame
  - [ ] Resumption overhead <5s for 100,000 files
  - [ ] Memory footprint <500MB (baseline + 4×chunk_size)
  - [ ] Upload throughput network-limited with 4 parallel workers
- [ ] **T100** Cross-platform testing (Linux, macOS, Windows builds)

---

## Dependencies Graph

```
Setup (T001-T006)
  ↓
Contract Tests (T007-T014) [All Parallel]
  ↓
Integration Tests (T015-T022) [All Parallel]
  ↓
Models (T023-T032) [All Parallel]
  ↓
Storage Layer (T033-T036) [Sequential: T033 → T034 → T035, T030 → T036]
  ↓
Libraries [Groups can be parallel]:
  ├─ OVH Client (T037-T043) [T037 first, then T038-T043 parallel]
  ├─ Encryption (T044-T047) [T044 → T045, T046 → T047]
  ├─ File Scanning (T048-T050) [T048 → T049, T050 parallel]
  ↓
Upload Orchestration (T051-T056) [Sequential: T051 → others]
  ↓
CLI Commands (T057-T066) [T057 first, then T058-T066 parallel]
  ↓
TUI Components (T067-T070) [T067 → T068, T069, T070]
  ↓
Integration (T071-T078) [Three groups parallel]
  ↓
Polish (T079-T100) [Multiple parallel groups]
```

---

## Parallel Execution Examples

### Example 1: Contract Tests (Phase 3.2 start)
```bash
# All contract tests can run in parallel (different files, no dependencies)
# Launch 8 contract tests simultaneously:
go test ./tests/contract/ovh_list_test.go
go test ./tests/contract/ovh_put_test.go
go test ./tests/contract/ovh_multipart_init_test.go
go test ./tests/contract/ovh_upload_part_test.go
go test ./tests/contract/ovh_complete_multipart_test.go
go test ./tests/contract/ovh_head_test.go
go test ./tests/contract/ovh_coldtier_test.go
go test ./tests/contract/kms_vault_test.go
```

### Example 2: Integration Tests (Phase 3.2 middle)
```bash
# All integration tests can run in parallel (isolated scenarios)
# Launch 8 integration tests simultaneously:
go test ./tests/integration/archive_workflow_test.go
go test ./tests/integration/resume_test.go
go test ./tests/integration/coldtier_test.go
go test ./tests/integration/encryption_test.go
go test ./tests/integration/filtering_test.go
go test ./tests/integration/cancellation_test.go
go test ./tests/integration/error_retry_test.go
go test ./tests/integration/cli_json_test.go
```

### Example 3: Data Models (Phase 3.3 start)
```bash
# All model structs can be created in parallel (different files)
# Launch 10 model tasks simultaneously:
# T023-T032 (ArchivePlan, SourceDirectory, OVHDestination, etc.)
```

### Example 4: CLI Commands (Phase 3.3 middle)
```bash
# After T057 (root command) completes, all subcommands parallel:
# T058-T066 (plan create, plan list, sync, resume, status, coldtier commands)
```

### Example 5: Unit Tests (Phase 3.5)
```bash
# All unit tests can run in parallel (isolated test files)
# Launch 8 unit test tasks simultaneously:
# T079-T086 (filter_test, chunker_test, metadata_test, etc.)
```

---

## Notes

### TDD Enforcement
- **Phase 3.2 MUST complete** before any Phase 3.3 implementation
- Run `make test` after writing tests to verify they fail
- Commit failed tests: `git commit -m "test: add contract tests for OVH API (RED)"`
- Implement code to make tests pass
- Commit passing tests: `git commit -m "feat: implement OVH API client (GREEN)"`

### Parallel Task Rules
- **[P] marker** means different files with no shared dependencies
- **No [P] marker** means sequential (same file or dependency chain)
- Always verify test failures before implementing
- Commit after each task or logical group

### File Path Precision
Every task specifies exact file path to avoid ambiguity:
- ✅ Good: `internal/archiveplan/plan.go`
- ❌ Bad: "Create archive plan model"

### Conflict Avoidance
Same-file tasks are sequential to prevent merge conflicts:
- T051 (uploader.go) blocks T052-T056 (same module)
- T037 (client.go) blocks T038-T043 (shared client dependency)

---

## Validation Checklist

- [x] All contracts have corresponding tests (T007-T014 cover 3 contract files)
- [x] All entities have model tasks (T023-T032 cover 10 entities from data-model.md)
- [x] All tests come before implementation (Phase 3.2 before 3.3)
- [x] Parallel tasks truly independent (verified file paths)
- [x] Each task specifies exact file path
- [x] No task modifies same file as another [P] task

---

## Summary

**Total Tasks**: 100  
**Parallel Opportunities**: 58 tasks marked [P]  
**Sequential Dependencies**: 42 tasks  
**Estimated Implementation Time**: 6-8 weeks (with TDD discipline)

**Key Milestones**:
1. **Milestone 1** (Week 1): Setup + Contract Tests passing (T001-T014)
2. **Milestone 2** (Week 2): Integration Tests passing (T015-T022)
3. **Milestone 3** (Week 3-4): Core models + libraries (T023-T056)
4. **Milestone 4** (Week 5): CLI + TUI functional (T057-T070)
5. **Milestone 5** (Week 6): Integration complete (T071-T078)
6. **Milestone 6** (Week 7-8): Polish + validation (T079-T100)

**Constitution Compliance**: All tasks follow TDD (Principle 3), modular libraries (Principle 1), CLI-first (Principle 2), with explicit contracts (Principle 4) and observability (Principle 5).

Ready for execution! 🚀

````