# Implementation Plan: Rewrite Core Database and Discovery Logic in Go

## Phase 1: Project Scaffolding [checkpoint: 993a738]
- [x] Task: Initialize Go module and folder structure. (ecf2eed)
    - [ ] Create `go.mod`.
    - [ ] Establish directory structure (`cmd/`, `internal/core`, `internal/db`, `internal/env`).
- [x] Task: Define project-wide constants and versioning. (a3c62aa)
    - [ ] Implement `constants.go` with version, keys, and default paths.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Project Scaffolding' (Protocol in workflow.md) (993a738)

## Phase 2: Domain Models & Environment [checkpoint: a1a9037]
- [x] Task: Implement Core Models. (727fb3b)
    - [ ] Define `Conversation`, `DatabaseSnapshot`, and `RecoveryResult` structs in `internal/core/models.go`.
- [x] Task: Implement Environment Utilities. (bf50666)
    - [ ] Port platform-specific path detection logic to `internal/env/paths.go`.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Domain Models & Environment' (Protocol in workflow.md) (a1a9037)

## Phase 3: File Discovery & Artifact Parsing [checkpoint: 9a2ed3d]
- [x] Task: Implement .pb Conversation Discovery. (0cbdb08)
    - [ ] Write tests for file scanning.
    - [ ] Implement scanner in `internal/core/scanner.go`.
- [x] Task: Implement Brain Artifact Parser. (0cbdb08)
    - [ ] Write tests for title extraction from markdown.
    - [ ] Implement parser in `internal/core/artifacts.go`.
- [x] Task: Conductor - User Manual Verification 'Phase 3: File Discovery & Artifact Parsing' (Protocol in workflow.md) (9a2ed3d)

## Phase 4: Database Foundation [checkpoint: 085c698]
- [x] Task: Implement SQLite Connection Manager. (d9527ff)
    - [ ] Set up `modernc.org/sqlite` dependency.
    - [ ] Implement safe connection opening/closing in `internal/db/connection.go`.
- [x] Task: Implement Basic Database Scanner. (0c28b79)
    - [ ] Write tests using a mock SQLite database.
    - [ ] Implement index extraction logic in `internal/db/operations.go`.
- [x] Task: Conductor - User Manual Verification 'Phase 4: Database Foundation' (Protocol in workflow.md) (085c698)
