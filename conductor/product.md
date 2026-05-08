# Initial Concept
The goal is to rewrite the Agmercium Recovery Suite (an unofficial Antigravity IDE database manager) from Python to Go. This involves porting the core database logic, the recovery pipeline, the CLI, and the full-featured TUI. The primary motivations are improved performance, static typing, and the ability to distribute a single, high-performance binary without requiring a Python installation.

# Product Definition: Antigravity Database Manager (Go Edition)

## Vision
To provide a fast, reliable, and portable tool for Antigravity IDE users to manage and recover their conversation history. By moving to Go, we aim to eliminate the Python dependency while providing a more robust and performant experience.

## Target Users
- **Antigravity IDE Users:** Developers who encounter the "disappearing history" bug.
- **Power Users:** Developers who want to manage backups, merge databases, or migrate workspace paths.
- **Automation Engineers:** Users who need to script database operations or run them in CI/CD.

## Key Features
- **Full Recovery Pipeline:** Automatically rebuilds `state.vscdb` indices from raw `.pb` files.
- **Interactive TUI:** A high-fidelity terminal interface for browsing conversations and managing databases.
- **Headless CLI:** A robust command-line interface for automation and SSH environments.
- **Database Management:** Backup, restore, merge, and "repair" operations for `.vscdb` files.
- **Workspace Migration:** Tools to rebind conversations when projects are moved or renamed.
- **Diagnostics:** Deep inspection of Protobuf payloads to detect and fix corruption.

## Success Criteria
- **Feature Parity:** 100% functional and behavioral equivalence with the Python implementation has been achieved.
- **Zero Dependencies:** The final binary should be statically linked and require no external runtime.
- **Safety:** Automatic backups and atomic operations ensure user data is never lost.
- **Performance:** Recovery and scanning operations should be significantly faster than the Python implementation.
ementation.
