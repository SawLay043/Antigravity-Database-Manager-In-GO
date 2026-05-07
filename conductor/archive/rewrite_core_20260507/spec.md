# Specification: Rewrite Core Database and Discovery Logic in Go

## Objective
Establish the technical foundation for the Go-based rewrite of the Antigravity Database Manager. This track focuses on the "brain" of the application: identifying the environment, discovering recoverable data, and establishing a safe connection to the IDE's internal database.

## Background
The existing Python implementation uses a modular architecture where the core logic is separated from the UI. This track will port the most critical pieces of that core logic to Go, ensuring that the fundamental data processing capabilities are ready before any UI work begins.

## Scope
- **Environment Detection:** Logic to locate Antigravity IDE data directories and the `state.vscdb` database across Windows, macOS, and Linux.
- **Data Models:** Struct definitions for database snapshots, conversation metadata, and recovery results.
- **Protobuf/JSON Discovery:** Scanning the file system for `.pb` conversation files and extracting titles from associated brain artifacts (markdown files).
- **SQLite Integration:** Setting up `modernc.org/sqlite` and implementing read-only scanning of the `state.vscdb` index.

## Technical Requirements
- **Go Version:** 1.21+
- **Database Driver:** `modernc.org/sqlite` (CGO-free).
- **Architecture:** Packages should be organized under `pkg/` or `internal/` following Go best practices.
- **Error Handling:** Use idiomatic Go error handling with wrapped errors for context.
- **Portability:** Ensure all path operations use `os.PathSeparator` or `path/filepath`.

## Acceptance Criteria
- Go module successfully initialized.
- Environment detection correctly identifies the Antigravity database path on the current OS.
- File scanner identifies the correct number of `.pb` files in a mock directory.
- Title parser correctly extracts titles from mock `task.md` and `implementation_plan.md` files.
- Database scanner can read existing entries from a `state.vscdb` file without modification.
- Unit test coverage for all new packages is >80%.
