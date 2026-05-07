# Specification: Interactive Database Browser

## Objective
Implement the interactive core of the Antigravity Database Manager TUI. This track focuses on enabling users to browse their conversation history, see the status of their database, and navigate through the application's primary views.

## Background
The foundation of the TUI is in place, but it lacks interactivity. Users need to be able to see exactly which conversations are "registered" in the database versus which ones exist as raw Protobuf files on disk. This is the first step towards the recovery functionality.

## Scope
- **View Management:** Implement a state-driven view switcher in the `AppModel` (e.g., Home, Conversation List, Help).
- **Real-Time Scanning:** Update the TUI to perform a real scan of the Antigravity environment on startup or refresh.
- **Interactive Conversation List:** Use `charmbracelet/bubbles/list` to display discovered conversations.
- **Enhanced Home View:** Replace placeholders with real data from `internal/db.ScanDatabase`.
- **Detail View:** A view to inspect metadata for a specific selected conversation.

## Technical Requirements
- **Bubble Tea Components:** `list`, `spinner`, `help`.
- **Data Flow:** The TUI should call `internal/db` and `internal/core` to gather data.
- **Performance:** Scanning should happen asynchronously or be fast enough not to block the TUI initialization significantly.

## Acceptance Criteria
- Running the application launches the TUI into a "Home" view with real environment data.
- Pressing 'L' or 'Enter' navigates to the "Conversation List" view.
- The list is searchable, scrollable, and displays UUIDs and (where available) titles.
- Each list item clearly shows if it is "In DB" or "Disk Only".
- Pressing 'Esc' or 'Backspace' navigates back to the Home view.
- Pressing 'q' exits the application.
