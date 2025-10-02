<!--
Sync Impact Report
Version: (none) → 1.0.0
Modified Principles: (initial adoption)
Added Sections: Core Principles; Additional Constraints & Quality Standards; Development Workflow & Quality Gates; Governance
Removed Sections: none
Templates Requiring Updates:
	.specify/templates/plan-template.md ✅ updated (version reference)
	.specify/templates/spec-template.md ✅ no changes needed (already generic)
	.specify/templates/tasks-template.md ✅ no changes needed (already generic)
	.specify/templates/commands/* (directory absent) ✅ none
Deferred TODOs: none
-->

# Syncage Project Constitution

## Core Principles

### 1. Library-First & Modular Boundaries
The codebase is organized as small, cohesive libraries with a single, testable
responsibility. Each library MUST:
1. Declare a clear purpose in a top-of-file doc comment / README fragment.
2. Be independently testable (no hidden global state; deterministic inputs/outputs).
3. Avoid circular dependencies (build fails if detected; treat as violation).
4. Expose a minimal public interface; internal symbols remain private.
5. Be removable without causing unrelated feature breakage (loose coupling metric).
Rationale: Modular libraries enable parallel development, fast refactors, and
test isolation while constraining accidental architectural sprawl.

### 2. CLI-First, Text I/O Interfaces
All executable capabilities MUST be invocable via a CLI command using pure
stdin/args → stdout (data) and stderr (diagnostics). Requirements:
1. Support --format=json for machine consumption AND a human-readable default.
2. Zero interactive prompts unless explicitly flagged with --interactive.
3. Exit codes: 0 success; 64 usage; 65 data; 70 internal error; document others.
4. Commands MUST be idempotent when side effects are not inherent (e.g., queries).
5. Every library exposing behavior provides a thin CLI adapter (no business logic in CLI layer).
Rationale: Text protocols simplify automation, observability, tool chaining, and
AI agent integration without lock‑in to a specific runtime.

### 3. Test-First (TDD Non-Negotiable)
The implementation order is: specify → write failing tests → implement → refactor.
Rules:
1. No production code without a failing test committed first.
2. Red-Green-Refactor steps recorded in incremental commits (squash optional later).
3. Contract tests define external behaviors; unit tests lock down critical logic; integration tests verify realistic flows.
4. New public surface (function, CLI flag, file format) MUST have at least one test asserting success + one asserting failure mode.
5. Flaky tests are treated as production defects and MUST be fixed or quarantined within 24h.
Rationale: TDD enforces clarity, drives modular design, and preserves sustainable change velocity.

### 4. Integration & Contract Verification
Inter-library and external interactions are governed by explicit contracts.
Rules:
1. Each external API / boundary gets a schema (OpenAPI/JSON Schema/interface) committed.
2. Contract tests run in CI and MUST fail on breaking response/shape changes.
3. Shared schemas versioned with semantic tagging; consumers pin versions.
4. Integration tests target user-centric flows (not duplicating unit assertions) and MUST cover at least: success path, validation failure, and one resilience scenario.
5. Backward incompatible contract changes REQUIRE a migration note before merge.
Rationale: Explicit contracts reduce regressions and uncoordinated breaking changes.

### 5. Observability, Versioning & Simplicity
Three inseparable pillars ensuring maintainability.
Observability:
1. Structured logs (JSON) at library boundaries; no ad-hoc print debugging.
2. Each CLI command supports --verbose and --trace levels.
3. Error paths emit machine-parseable diagnostics (code + message field).
Versioning:
4. Semantic Versioning (MAJOR.MINOR.PATCH) for published libraries & schemas.
5. Breaking behavior change (even if type-safe) increments MAJOR.
6. Added backward-compatible capability increments MINOR.
7. Implementation-only / docs / non-behavioral adjustments increment PATCH.
Simplicity:
8. Prefer deletion over abstraction: Introduce patterns only after 2 concrete duplications.
9. No premature optimization: add metrics first, then optimize with evidence.
10. Each PR MUST justify any new dependency (security, footprint, necessity).
Rationale: Unified approach avoids operational blindness and architectural bloat.

## Additional Constraints & Quality Standards
1. Dependency Governance: Direct runtime dependencies MUST be minimal; unused deps removed within the same PR they are detected.
2. Security Baseline: All code paths handling external input perform explicit validation; no implicit trust of environment or filesystem.
3. Performance Budgets: Establish per-feature p95 targets early; failing to meet budget blocks release unless exception documented.
4. Licensing Compliance: Only OSI-approved licenses allowed unless legal review recorded.
5. Reproducibility: Builds MUST be deterministic (lockfiles committed; generated code reproducible).
6. Documentation Currency: Modified public behavior MUST update quickstart / CLI help in same PR.

## Development Workflow & Quality Gates
1. Branch Naming: feature branches = feat/<ticket|slug>; breaking changes = break/<slug>.
2. Required PR Checklist: tests added & passing; contract impacts reviewed; docs updated; dependency justification present.
3. CI Gates (fail build if violated):
	 - Lint + formatting clean
	 - 100% of new/changed lines covered by some test (line or branch acceptable)
	 - No introduced TODO without linked issue
	 - Contract diff approved when schemas change
4. Merge Strategy: Squash by default; conventional commit message summarizing scope.
5. Release Notes: Auto-generated from conventional commits; manual curation for Major releases.
6. Periodic Review: Monthly audit of principles adherence; log deviations + remediation plan.

## Governance
Authority & Scope:
1. This Constitution supersedes ad-hoc conventions; conflicts resolved in its favor.
2. Amendments require: proposal PR, impact analysis (breaking? governance? passive?), version bump rationale, and reviewer quorum (≥2 maintainers).
3. Emergency Fix Clause: Security or availability hotfix may bypass TDD temporarily ONLY if a failing regression test is added within the same day.

Versioning of Constitution:
1. MAJOR: Removal or redefinition of a principle or governance rule incompatible with prior practices.
2. MINOR: Addition of a new principle or substantial expansion of an existing one.
3. PATCH: Clarifications, wording improvements, non-semantic edits.

Compliance:
1. Every PR template (future enhancement) SHOULD auto-reference a Constitution version; reviewers confirm no principle violation.
2. Violations MUST document justification + time-bounded remediation in a tracking table.
3. Quarterly (or sooner) retrospective may propose amendments based on recurring justified deviations.

Amendment Workflow Summary:
Proposal → Discussion (≤5 days) → Vote (simple majority of maintainers) → Merge → Version bump → Update dependent templates → Announce.

Runtime Guidance:
At present, runtime development guidance is contained here. If specialized operational practices grow, introduce `RUNTIME_GUIDE.md` and reference it from this section (future iteration).

**Version**: 1.0.0 | **Ratified**: 2025-10-02 | **Last Amended**: 2025-10-02