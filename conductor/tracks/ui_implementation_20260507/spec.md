# Specification: Implement CLI and TUI Entry Points

## Objective
Provide the executable entry points for the Antigravity Database Manager. This track focuses on creating a robust CLI using Cobra and an interactive, visually appealing TUI using the Charm Bracelet stack (Bubble Tea, Lip Gloss).

## Background
With the core logic implemented in Go, we now need a way for users to interact with the tool. Following the architecture of the Python version, we will support both a headless CLI for automation and an interactive TUI for manual recovery tasks.

## Scope
- **CLI (Cobra):** Implement the root command and a `scan` subcommand to report on the current database and environment.
- **TUI (Bubble Tea):** Implement a base TUI application shell with a "Home" view that displays the information from the `scan` command.
- **Project Structure:** Establish the `cmd/agmercium` entry point that routes between CLI and TUI based on flags or terminal state.
- **Theming:** Set up base styles and adaptive colors using Lip Gloss.

## Technical Requirements
- **CLI Library:** `spf13/cobra`
- **TUI Library:** `charmbracelet/bubbletea`
- **Styling Library:** `charmbracelet/lipgloss`
- **Architecture:** MVU (Model-View-Update) for the TUI.

## Acceptance Criteria
- Running `go run cmd/agmercium/main.go --help` shows a well-formatted help message.
- Running `go run cmd/agmercium/main.go scan` outputs a summary of the Antigravity environment and database health.
- Running `go run cmd/agmercium/main.go` (without args) launches the TUI.
- TUI "Home" view correctly displays the scanned database information.
- All UI code follows the `product-guidelines.md`.
