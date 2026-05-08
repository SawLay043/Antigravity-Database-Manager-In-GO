# Specification: Full Feature Parity

## Objective
The goal of this track is to reach 100% functional and behavioral equivalence with the original Python implementation of the Antigravity Database Manager. This ensures that the Go port is not just a visual clone, but a robust, production-ready replacement capable of handling all database management, recovery, and repair tasks.

## Scope
- **Core Engine Port:**
    - Manual Protobuf Wire Format encoder/decoder (no external `.proto` dependencies, matching original logic).
    - SQLite transaction-safe write operations with automatic backups.
    - Brain artifact parsing for title resolution and workspace inference.
    - `storage.json` management (deep-key patching and deletion).
- **Advanced Operations:**
    - Selective and additive database merging.
    - 6-phase conversation recovery pipeline.
    - Protobuf corruption diagnosis and autonomous repair.
    - Workspace migration and path normalization.
- **TUI Completion:**
    - Full implementation of all wizards (Merge, Recovery).
    - Specialized browsers (Workspace, Storage).
    - Diagnostic overlays and status reporting.

## Technical Constraints
- **Zero-Dependency Protobuf:** Must use manual byte manipulation as in the original to ensure identical bit-for-bit output for legacy compatibility.
- **ACID Compliance:** All writes must be wrapped in SQLite transactions and preceded by a filesystem-level backup.
- **Platform Parity:** Must maintain support for Windows, macOS, and Linux pathing and process detection.

## Success Criteria
- The Action Menu in the Home view is fully functional for both current and backup databases.
- The Conversation Browser displays full metadata (Titles, Workspaces, Timestamps).
- All 6 phases of the recovery pipeline execute successfully and produce valid `.vscdb` files.
- Merge operations correctly handle UUID collisions according to selected strategies.
- Unit tests verify that Go-encoded Protobuf blobs are identical to Python-encoded ones.
