# Implementation Plan: Implement CLI and TUI Entry Points

## Phase 1: CLI Foundation (Cobra) [checkpoint: a56b0b3]
- [x] Task: Set up Cobra root command. (7601d82)
    - [ ] Create `cmd/agmercium/main.go` and `internal/ui/cli/root.go`.
- [x] Task: Implement `scan` subcommand. (7601d82)
    - [ ] Create `internal/ui/cli/scan.go`.
    - [ ] Integrate with `internal/db.ScanDatabase`.
- [x] Task: Conductor - User Manual Verification 'Phase 1: CLI Foundation (Cobra)' (Protocol in workflow.md) (a56b0b3)

## Phase 2: TUI Foundation (Bubble Tea) [checkpoint: 24e7fdb]
- [x] Task: Implement TUI application shell. (62c7b0d)
    - [ ] Set up basic Bubble Tea model in `internal/ui/tui/app.go`.
- [x] Task: Create Home View. (a0293ec)
    - [ ] Implement layout and data display in `internal/ui/tui/views/home.go`.
- [x] Task: Conductor - User Manual Verification 'Phase 2: TUI Foundation (Bubble Tea)' (Protocol in workflow.md) (24e7fdb)

## Phase 3: Styling & Integration [checkpoint: cc42f75]
- [x] Task: Define TUI Theme. (898b71c)
    - [ ] Set up Lip Gloss styles in `internal/ui/tui/theme/style.go`.
- [x] Task: Final Routing & Main Loop. (f21fc8b)
    - [ ] Update `main.go` to handle TUI launch vs CLI execution.
- [x] Task: Conductor - User Manual Verification 'Phase 3: Styling & Integration' (Protocol in workflow.md) (cc42f75)

## Phase: Review Fixes
- [x] Task: Apply review suggestions (a2ab3b9)
