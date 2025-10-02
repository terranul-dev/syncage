# Research: OVH Cloud Object Storage Archive CLI

**Date**: 2025-10-02  
**Feature**: 001-force-build-a

## Research Questions

### 1. Go TUI Framework Selection
**Decision**: Charmbracelet Bubbletea + Lipgloss + Bubbles  
**Rationale**:
- Bubbletea: Elm-inspired architecture with clean state management, perfect for interactive CLI
- Lipgloss: Terminal styling with composable components for visual appeal
- Bubbles: Pre-built components (progress bars, spinners, lists) reduce implementation time
- Active community, excellent documentation, MIT licensed
- Aligns with constitution principle 5 (dependency justification: mature, maintained, OSI-approved)

**Alternatives Considered**:
- tview: More widget-heavy, less composable for custom layouts
- termui: Event-driven but less elegant state management than Bubbletea's Elm model
- Raw termbox-go: Too low-level, would violate simplicity principle

### 2. OVH Object Storage Go SDK
**Decision**: Use official OVH Go SDK (github.com/ovh/go-ovh) + AWS S3 SDK for OpenStack Swift compatibility  
**Rationale**:
- OVH Object Storage uses OpenStack Swift with S3-compatible API
- AWS SDK v2 (github.com/aws/aws-sdk-go-v2) provides robust S3 operations with retry/backoff built-in
- OVH SDK handles authentication, AWS SDK handles object operations
- Both well-maintained, Apache 2.0/MIT licensed
- ETag support native in S3 API responses

**Alternatives Considered**:
- Pure OpenStack Swift client: Less mature Go ecosystem
- HTTP client direct to API: Reinventing retry logic violates simplicity principle
- Single OVH SDK only: Limited object storage operation coverage

### 3. External Key Management Service Integration
**Decision**: HashiCorp Vault Go client (github.com/hashicorp/vault/api) as reference implementation  
**Rationale**:
- Vault is industry-standard KMS with strong Go SDK
- Interface-based design allows swapping KMS providers (AWS KMS, Azure Key Vault, etc.)
- MPL 2.0 license (OSI-approved)
- Provides key versioning, rotation, auditing out-of-box

**Alternatives Considered**:
- Cloud provider-specific KMS: Locks into single cloud, violates portability
- Local key files: Security risk for production use cases
- Design approach: Abstract behind `internal/encryption/kms.go` interface for provider flexibility

### 4. Streaming Encryption for Large Files
**Decision**: AES-256-GCM with Go crypto/cipher streaming  
**Rationale**:
- GCM mode provides authenticated encryption (integrity + confidentiality)
- Native Go crypto library (no external dependency)
- Streaming via cipher.StreamWriter avoids memory pressure
- NIST-approved algorithm, FIPS 140-2 compliant
- Initialization vectors generated per-file, stored in object metadata

**Alternatives Considered**:
- ChaCha20-Poly1305: Faster on platforms without AES-NI but less widespread support
- AES-CBC: Requires padding, no authentication, less secure
- External crypto libraries: Unnecessary dependency when stdlib sufficient

### 5. XDG Base Directory Specification Compliance
**Decision**: github.com/adrg/xdg library for cross-platform XDG paths  
**Rationale**:
- Handles Linux XDG spec + macOS/Windows equivalents automatically
- Config: `~/.config/syncage/` (or equivalent)
- State: `~/.local/state/syncage/` (progress, session state)
- Cache: `~/.cache/syncage/` (temporary upload staging)
- MIT licensed, actively maintained

**Alternatives Considered**:
- Manual path construction: Error-prone across platforms
- os.UserConfigDir only: Doesn't cover state/cache separation

### 6. Progress State Persistence Format
**Decision**: JSON with atomic file writes  
**Rationale**:
- Human-readable for debugging (constitution principle 5: observability)
- Native encoding/json support in stdlib
- Atomic write via temp file + rename prevents corruption on crashes
- Versioned schema (v1.0) for future migration paths
- Gzip compression optional for large directory manifests

**Alternatives Considered**:
- Protocol Buffers: Binary format reduces debuggability
- SQLite: Overkill for single-user sequential writes
- Plain text: Lacks structure for complex state

### 7. Chunked Upload Strategy
**Decision**: Multipart upload with S3 SDK (min 5MB chunk except last)  
**Rationale**:
- S3 multipart upload natively supports resume via part ETags
- SDK handles retry logic per part
- Configurable chunk size (default 100MB > S3 min 5MB requirement)
- Part completion tracking in progress state enables precise resumption

**Alternatives Considered**:
- Single PUT for all files: Cannot resume large files
- Custom chunking protocol: Reinventing S3 multipart violates simplicity

### 8. Concurrency & Rate Limiting
**Decision**: Worker pool pattern with semaphore (golang.org/x/sync/semaphore)  
**Rationale**:
- Semaphore limits concurrent uploads (default 4, user-configurable)
- Prevents overwhelming OVH API rate limits
- Context-based cancellation for graceful shutdown
- Integrates with exponential backoff on 429/503 errors (AWS SDK built-in)

**Alternatives Considered**:
- Unbounded goroutines: Risk of rate limit violations, memory pressure
- Third-party rate limiter: golang.org/x/time/rate sufficient for basic needs

### 9. Testing Strategy
**Decision**: Table-driven tests + testify/assert + httptest for API mocking  
**Rationale**:
- Table-driven tests align with Go idioms (constitution principle: simplicity)
- testify/assert reduces boilerplate while remaining readable
- httptest.Server for contract testing OVH API without live calls
- Integration tests use Docker containers for real S3-compatible storage (MinIO)

**Alternatives Considered**:
- Live API tests only: Slow, brittle, costs money
- No assertion library: Verbose if/err checks reduce readability

### 10. CLI Flag Parsing & Configuration
**Decision**: spf13/cobra for command structure + spf13/viper for config  
**Rationale**:
- Cobra: Industry-standard Go CLI framework (kubectl, gh, hugo use it)
- Automatic help generation (constitution: documentation currency)
- Viper: Unified config from files, env vars, flags (precedence: flag > env > config)
- Apache 2.0 licensed, mature ecosystem
- **Configuration Precedence**: CLI flags override environment variables override config file (standard Viper behavior)

**Alternatives Considered**:
- stdlib flag package: Lacks subcommand support, manual help generation
- urfave/cli: Less composable than cobra for complex command trees

### 11. Structured Logging
**Decision**: log/slog (Go 1.21+ stdlib) with JSON handler  
**Rationale**:
- Native structured logging since Go 1.21 (no external dependency)
- JSON output for machine parsing (constitution principle 5)
- Level-based filtering (--verbose=info, --trace=debug)
- Context propagation for request tracing

**Alternatives Considered**:
- zap/zerolog: Faster but constitution favors stdlib when sufficient
- logrus: Pre-slog era, now superseded by stdlib

---

## Security Baseline

**Assumptions**:
- XDG path validation prevents directory traversal (stdlib `filepath.Clean`)
- External KMS (Vault) trusted for key management; no local key storage
- OVH S3 API requires TLS 1.2+ (enforced by AWS SDK v2)
- File permissions: config files 0600, state files 0644, cache files 0644
- Credential rotation: User responsibility (Viper reloads on SIGHUP)

**Testing Strategy**: Security validation deferred to integration phase (T071-T078 cover credential handling, encryption round-trip, XDG compliance)

## Technology Stack Summary

| Component | Technology | License | Justification |
|-----------|-----------|---------|---------------|
| Language | Go 1.21+ | BSD-3 | Performance, concurrency, stdlib richness |
| TUI Framework | Bubbletea + Lipgloss + Bubbles | MIT | Best-in-class Go TUI with composable design |
| Object Storage API | AWS SDK v2 (S3) + OVH SDK | Apache 2.0 / MIT | S3 compatibility with OVH-specific auth |
| Key Management | Vault API (interface-based) | MPL 2.0 | Industry standard, swappable providers |
| Encryption | crypto/cipher (stdlib AES-GCM) | BSD-3 | NIST-approved, streaming support |
| XDG Paths | adrg/xdg | MIT | Cross-platform XDG compliance |
| CLI Framework | cobra + viper | Apache 2.0 | Industry standard, auto-help generation |
| Logging | log/slog (stdlib) | BSD-3 | Native structured logging |
| Testing | testing + testify + httptest | MIT | Go idioms + assertion helpers |
| Concurrency | golang.org/x/sync/semaphore | BSD-3 | Worker pool with backpressure |

## Performance Budgets

Based on spec requirements and research:

| Metric | Target | Rationale |
|--------|--------|-----------|
| File enumeration | <1s for 10k files | Streaming avoids memory load |
| UI responsiveness | <100ms per frame | Bubbletea event loop efficiency |
| Upload throughput | Network-limited | 4 parallel uploads saturate typical bandwidth |
| Memory footprint | <100MB baseline + 4×chunk_size | Streaming encryption + concurrent chunks |
| Resumption overhead | <5s for 100k files | JSON parse + indexing |
| Cold tier migration | <10s for 1000 objects | OVH API batch operations |

## Security Considerations

1. **Credentials**: Never log or display in plaintext; loaded from env/config only
2. **Encryption keys**: Fetched on-demand from KMS, never persisted to disk
3. **Progress state**: Contains file paths but not content; readable only by user
4. **Temp files**: Cleaned up on exit, stored in XDG cache with restrictive permissions
5. **TLS**: Enforce HTTPS for all OVH API calls (AWS SDK default)

## Open Questions Resolved

All critical unknowns from Technical Context now have concrete decisions. No remaining blockers for Phase 1 design.
