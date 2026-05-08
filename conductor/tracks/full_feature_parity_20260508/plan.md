# Implementation Plan: Full Feature Parity

## Objective
Achieve 100% feature parity with the original Python program. This includes all core logic (Protobuf engine, recovery pipeline, merge logic, storage manager) and all TUI views (Workspace Browser, Storage Browser, Wizards).

## Key Files & Context
- `internal/core/`: Models, Protobuf engine, Artifact parser, Storage manager.
- `internal/db/`: Connection, read/write operations (merge, recovery, rename, delete).
- `internal/ui/tui/views/`: Implementation of advanced views (Merge, Recovery, Storage, Workspace).

## Implementation Steps

### Phase 1: Protobuf Engine & Basic Introspection [checkpoint: af063c7]
- [x] Task: Port `ProtobufEncoder` to Go in `internal/core/protobuf.go`. f0dcb28
    - [x] Implement `WriteVarint`, `WriteStringField`, `WriteBytesField`, etc.
    - [x] Implement `DecodeVarint`, `SkipField`, `StripField`.
    - [x] Implement `BuildTrajectoryEntry` with patching support.
- [x] Task: Complete `internal/db/operations.go` with real Protobuf parsing. 0a6cc6a
    - [x] Implement `GetPBMetrics` using the new encoder.
    - [x] Implement `GetJSONCount` with real JSON parsing of the `ChatSessionStore.index`.
    - [x] Implement `ListConversations` to return full metadata.
- [x] Task: Port `ArtifactParser` to `internal/core/artifacts.go`. 03869ae

### Phase 2: Core Write Operations [checkpoint: 8a0f5f6]
- [x] Task: Implement `RestoreBackup` and `CreateEmptyDB` in `internal/db/operations.go`. cc5d854
- [x] Task: Implement `RenameConversation` and `DeleteConversation` (requires PB rebuilding). f301f33
- [x] Task: Implement `MigrateWorkspace`. 988bc38

### Phase 3: Merge Logic [checkpoint: 8093f40]
- [x] Task: Implement `ComputeMergeDiff` in `internal/db/operations.go`. 1d8e2da
- [x] Task: Implement `ExecuteMerge` and `ExecuteSelectiveMerge`. 1d50cbf

### Phase 4: Full Recovery Pipeline [checkpoint: bb57c16]
- [x] Task: Implement `ResolveTitle` logic. d35e51d
- [x] Task: Implement `RunRecoveryPipeline` (6-phase process). a5b1c4c

### Phase 5: Storage Manager [checkpoint: fb62ef9]
- [x] Task: Implement `internal/core/storage.go` to handle `storage.json`. 482906f
    - [x] Support flattening keys for tree display.
    - [x] Support patching and deleting keys.

### Phase 6: Advanced TUI Views [checkpoint: bb7dd2d]
- [x] Task: Implement **Text Viewer** view for raw conversation payloads. fbd21f2
- [x] Task: Implement **Workspace Browser** view. ebcd154
- [x] Task: Implement **Storage Browser** view. 92654c2
- [x] Task: Implement **Merge Wizard** (Source selection, Diff preview, Confirmation). b76773f
- [x] Task: Implement **Recovery Wizard** (Progress animation, Phase tracking). ca550b9

### Phase 7: Final Verification [checkpoint: finalized]
- [x] Task: Comprehensive testing of all ported logic. 432451f
- [x] Task: Final UX alignment and bug fixes. bb7dd2d

## Verification & Testing
- Unit tests for Protobuf engine (identical output to Python version).
- Integration tests for recovery and merge pipelines.
- Manual TUI walkthrough of all features.
