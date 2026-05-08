# Tech Stack: Antigravity Database Manager (Go Edition)

## Core Language
- **Go (Golang) 1.21+:** Chosen for its performance, safety, static typing, and excellent tooling for building system utilities and CLI/TUI applications.

## Database
- **modernc.org/sqlite:** A CGO-free SQLite implementation for Go. This ensures easy cross-compilation and a zero-dependency deployment experience, which is a key goal for this rewrite.

## Serialization & Data Formats
- **Protobuf (Manual Wire-Format):** A custom, zero-dependency implementation of the Protobuf Wire Format to ensure 100% bit-for-bit compatibility with legacy Antigravity databases, matching the original Python logic.
- **JSON (encoding/json):** For managing the `ChatSessionStore.index` and `storage.json` files.
- **Base64 (encoding/base64):** For handling the encoded blobs within the SQLite database.

## Terminal User Interface (TUI)
- **charmbracelet/bubbletea:** The industry-standard library for building interactive, terminal-based applications in Go using the Model-View-Update (MVU) architecture.
- **charmbracelet/lipgloss:** For sophisticated terminal styling, layouts, and adaptive color schemes.
- **charmbracelet/bubbles:** For reusable TUI components like text inputs, lists, and progress bars.

## Command Line Interface (CLI)
- **spf13/cobra:** For building robust, self-documenting CLI commands and subcommands.
- **spf13/pflag:** For POSIX-compliant flag handling.

## Testing & Quality Assurance
- **testing (stdlib):** The foundation for all unit and integration tests.
- **stretchr/testify:** For expressive assertions and mocking.

## Build & Distribution
- **Go Releaser:** For automating the build process across Windows, macOS, and Linux.
- **Static Linking:** All binaries will be statically linked to ensure zero external dependencies.
