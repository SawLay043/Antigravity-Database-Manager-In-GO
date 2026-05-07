# Implementation Plan: Interactive Database Browser

## Phase 1: View State & Navigation [checkpoint: bf0bc4d]
- [x] Task: Implement view switching logic in `AppModel`. (229379e)
    - [ ] Add `state` field to `AppModel`.
    - [ ] Update `Update` and `View` to handle multiple states.
- [x] Task: Create a shared Layout system. (d99d89d)
    - [ ] Implement consistent header/footer across views.
- [x] Task: Conductor - Phase 1 Verification (bf0bc4d)

## Phase 2: Data Integration [checkpoint: 40fa126]
- [x] Task: Connect TUI to Environment Scanner. (76fd027)
    - [ ] Use `internal/env.GetAntigravityDBPath` to populate the Home view.
- [x] Task: Implement Async Scanning. (7acaacb)
    - [ ] Update `Init` to trigger a database scan.
    - [ ] Handle `ScanResultMsg` in `Update`.
- [x] Task: Conductor - Phase 2 Verification (40fa126)

## Phase 3: Interactive Lists [checkpoint: 950ce07]
- [x] Task: Implement Conversation List View. (816531b)
    - [ ] Integrate `bubbles/list` into `internal/ui/tui/views/list.go`.
    - [ ] Map `internal/core.DiscoverConversations` results to list items.
- [x] Task: List Styling & Status. (f4d5219)
    - [ ] Add visual indicators (icons/colors) for DB vs Disk status.
- [x] Task: Conductor - Phase 3 Verification (950ce07)

## Phase 4: Conversation Details
- [x] Task: Implement Detail View. (5b2a905)
    - [x] Add `viewDetail` state.
    - [x] Create `internal/ui/tui/views/detail.go`.
- [x] Task: Conductor - Phase 4 Verification (5b2a905)

## Phase 5: UI/UX Alignment (Clone Original)
- [x] Task: Replicate original Theme & Palette. (2bcc9d6)
- [x] Task: Implement Enterprise Layout (Header/Footer). (2bcc9d6)
- [x] Task: Implement Split-Pane (Master-Detail) views. (2bcc9d6)
- [x] Task: Support Multiple Databases (Backups). (2bcc9d6)

## Phase 6: Final Verification [checkpoint: 8f195ee]
- [x] Task: Conductor - User Manual Verification 'Interactive Database Browser' (8f195ee)
