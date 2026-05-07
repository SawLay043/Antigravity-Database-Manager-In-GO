# Implementation Plan: Implement CLI and TUI Entry Points

## Phase 1: CLI Foundation (Cobra)
- [ ] Task: Set up Cobra root command.
    - [ ] Create `cmd/agmercium/main.go` and `internal/ui/cli/root.go`.
- [ ] Task: Implement `scan` subcommand.
    - [ ] Create `internal/ui/cli/scan.go`.
    - [ ] Integrate with `internal/db.ScanDatabase`.
- [ ] Task: Conductor - User Manual Verification 'Phase 1: CLI Foundation (Cobra)' (Protocol in workflow.md)

## Phase 2: TUI Foundation (Bubble Tea)
- [ ] Task: Implement TUI application shell.
    - [ ] Set up basic Bubble Tea model in `internal/ui/tui/app.go`.
- [ ] Task: Create Home View.
    - [ ] Implement layout and data display in `internal/ui/tui/views/home.go`.
- [ ] Task: Conductor - User Manual Verification 'Phase 2: TUI Foundation (Bubble Tea)' (Protocol in workflow.md)

## Phase 3: Styling & Integration
- [ ] Task: Define TUI Theme.
    - [ ] Set up Lip Gloss styles in `internal/ui/tui/theme/style.go`.
- [ ] Task: Final Routing & Main Loop.
    - [ ] Update `main.go` to handle TUI launch vs CLI execution.
- [ ] Task: Conductor - User Manual Verification 'Phase 3: Styling & Integration' (Protocol in workflow.md)
