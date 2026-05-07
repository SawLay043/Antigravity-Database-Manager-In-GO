# Product Guidelines: Antigravity Database Manager (Go Edition)

## Prose & Documentation Style
- **Clarity and Precision:** Use clear, direct language. Avoid jargon where possible, but use correct technical terminology for database and IDE concepts.
- **Tone:** Professional, helpful, and reassuring (essential for a recovery tool).
- **Documentation:** All public Go functions should have comments following standard Go conventions. The CLI help should be comprehensive and use consistent formatting.

## Branding & Visual Identity
- **Name:** Antigravity Database Manager (Go Edition) or `agmercium-go`.
- **TUI Style:**
    - Use a professional, high-contrast color palette (Blue/White/Black).
    - Leverage Unicode characters for borders and icons (box-drawing characters, symbols).
    - Animations should be subtle and functional (e.g., progress bars, loading indicators), never distracting.
    - Ensure accessibility (WCAG contrast levels where possible in terminal environments).

## UX & UI Principles
- **Safety First:** Always confirm destructive actions (delete, reset). Always create backups before writes.
- **Transparency:** Provide clear feedback for every operation. Show progress bars for long-running tasks.
- **Efficiency:** The TUI should be navigable via keyboard shortcuts. Search/filtering should be instantaneous.
- **Headless Compatibility:** The CLI should provide the same power as the TUI but in a scriptable format.
- **Robustness:** Gracefully handle edge cases like missing files, locked databases, or invalid Protobuf payloads. Provide actionable error messages.

## Technical Principles
- **Idiomatic Go:** Follow `uber-go/guide` or similar standard Go style.
- **Performance:** Optimize for fast file scanning and SQLite operations.
- **Portability:** Ensure the tool works identically across Windows, macOS, and Linux. Avoid CGO to simplify cross-compilation.
- **Testability:** Aim for high test coverage (>80%) for core logic. Use table-driven tests for complex scenarios.
