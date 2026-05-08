package db

import (
	"database/sql"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

func TestRunRecoveryPipeline(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "recovery_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	convsDir := filepath.Join(tempDir, "conversations")
	brainDir := filepath.Join(tempDir, "brain")
	os.MkdirAll(convsDir, 0755)
	os.MkdirAll(brainDir, 0755)

	// Mock 2 conversations
	uuids := []string{"uuid1", "uuid2"}
	for _, u := range uuids {
		os.WriteFile(filepath.Join(convsDir, u+".pb"), []byte("pb-content"), 0644)
		os.MkdirAll(filepath.Join(brainDir, u), 0755)
		os.WriteFile(filepath.Join(brainDir, u, "task.md"), []byte("# Title "+u), 0644)
	}

	res, err := RunRecoveryPipeline(dbPath, convsDir, brainDir)
	if err != nil {
		t.Fatalf("RunRecoveryPipeline failed: %v", err)
	}

	if !res.Success || res.ConversationsRebuilt != 2 {
		t.Errorf("Expected success with 2 rebuilt, got %+v", res)
	}

	// Verify DB content
	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	var pbB64 string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbB64)
	decoded, _ := base64.StdEncoding.DecodeString(pbB64)
	pe := core.ProtobufEncoder{}
	titles, _ := pe.ExtractExistingMetadata(decoded)
	if len(titles) != 2 || titles["uuid1"] != "Title uuid1" {
		t.Errorf("Expected 2 titles, got %v", titles)
	}

	var jsonIdx string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonIdx)
	if !strings.Contains(jsonIdx, "uuid1") || !strings.Contains(jsonIdx, "uuid2") {
		t.Errorf("JSON index missing UUIDs: %s", jsonIdx)
	}
}

func TestResolveTitle(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "resolve_title_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	convUUID := "test-uuid"
	brainDir := filepath.Join(tempDir, "brain")
	convsDir := filepath.Join(tempDir, "conversations")
	os.MkdirAll(filepath.Join(brainDir, convUUID), 0755)
	os.MkdirAll(convsDir, 0755)

	// Mock brain artifact
	os.WriteFile(filepath.Join(brainDir, convUUID, "task.md"), []byte("# Brain Title"), 0644)

	// Case 1: Brain artifact wins
	title, src := ResolveTitle(convUUID, nil, brainDir, convsDir)
	if title != "Brain Title" || src != "brain" {
		t.Errorf("Expected Brain Title (brain), got %s (%s)", title, src)
	}

	// Case 2: Existing DB title fallback
	existing := map[string]string{convUUID: "Existing Title"}
	title, src = ResolveTitle("other-uuid", existing, brainDir, convsDir)
	if title != "Existing Title" || src != "preserved" {
		// Wait, ResolveTitle takes convUUID as first arg.
		title, src = ResolveTitle(convUUID, existing, "empty_brain", convsDir)
		if title != "Existing Title" || src != "preserved" {
			t.Errorf("Expected Existing Title (preserved), got %s (%s)", title, src)
		}
	}
}

func TestExecuteMerge(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "merge_exec_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	srcPath := filepath.Join(tempDir, "source.vscdb")
	tgtPath := filepath.Join(tempDir, "target.vscdb")

	pe := core.ProtobufEncoder{}

	// Source: uuid1
	dbSrc, _ := sql.Open("sqlite", srcPath)
	dbSrc.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	e1 := pe.BuildTrajectoryEntry("uuid1", "Title 1", nil, 1000, 2000, nil)
	dbSrc.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, base64.StdEncoding.EncodeToString(e1))
	dbSrc.Close()

	// Target: empty
	dbTgt, _ := sql.Open("sqlite", tgtPath)
	dbTgt.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	dbTgt.Close()

	result, err := ExecuteMerge(srcPath, tgtPath, "add")
	if err != nil {
		t.Fatalf("ExecuteMerge failed: %v", err)
	}

	if !result.Success || result.Added != 1 {
		t.Errorf("Expected success with 1 added, got %+v", result)
	}

	// Verify target
	dbTgt, _ = sql.Open("sqlite", tgtPath)
	defer dbTgt.Close()
	var newPB string
	dbTgt.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&newPB)
	if newPB == "" {
		t.Error("Target PB index still empty after merge")
	}
}

func TestExecuteSelectiveMerge(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "merge_sel_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	srcPath := filepath.Join(tempDir, "source.vscdb")
	tgtPath := filepath.Join(tempDir, "target.vscdb")

	pe := core.ProtobufEncoder{}

	// Source: uuid1, uuid2
	dbSrc, _ := sql.Open("sqlite", srcPath)
	dbSrc.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	e1 := pe.BuildTrajectoryEntry("uuid1", "Title 1", nil, 1000, 2000, nil)
	e2 := pe.BuildTrajectoryEntry("uuid2", "Title 2", nil, 1000, 2000, nil)
	dbSrc.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, base64.StdEncoding.EncodeToString(append(e1, e2...)))
	dbSrc.Close()

	// Target: empty
	dbTgt, _ := sql.Open("sqlite", tgtPath)
	dbTgt.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	dbTgt.Close()

	// Selective merge only uuid1
	result, err := ExecuteSelectiveMerge(srcPath, tgtPath, []string{"uuid1"}, "add")
	if err != nil {
		t.Fatalf("ExecuteSelectiveMerge failed: %v", err)
	}

	if result.Added != 1 {
		t.Errorf("Expected 1 added, got %d", result.Added)
	}

	// Verify target contains only uuid1
	dbTgt, _ = sql.Open("sqlite", tgtPath)
	defer dbTgt.Close()
	var newPB string
	dbTgt.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&newPB)
	decoded, _ := base64.StdEncoding.DecodeString(newPB)
	titles, _ := pe.ExtractExistingMetadata(decoded)
	if len(titles) != 1 || titles["uuid1"] == "" {
		t.Errorf("Expected only uuid1 in target, got %v", titles)
	}
}

func TestComputeMergeDiff(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "merge_diff_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	srcPath := filepath.Join(tempDir, "source.vscdb")
	tgtPath := filepath.Join(tempDir, "target.vscdb")

	pe := core.ProtobufEncoder{}

	// Source: uuid-shared, uuid-source
	dbSrc, _ := sql.Open("sqlite", srcPath)
	dbSrc.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	e1 := pe.BuildTrajectoryEntry("uuid-shared", "Shared", nil, 1000, 2000, nil)
	e2 := pe.BuildTrajectoryEntry("uuid-source", "Source Only", nil, 1000, 2000, nil)
	dbSrc.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, base64.StdEncoding.EncodeToString(append(e1, e2...)))
	dbSrc.Close()

	// Target: uuid-shared, uuid-target
	dbTgt, _ := sql.Open("sqlite", tgtPath)
	dbTgt.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	e3 := pe.BuildTrajectoryEntry("uuid-shared", "Shared", nil, 1000, 2000, nil)
	e4 := pe.BuildTrajectoryEntry("uuid-target", "Target Only", nil, 1000, 2000, nil)
	dbTgt.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, base64.StdEncoding.EncodeToString(append(e3, e4...)))
	dbTgt.Close()

	diff, err := ComputeMergeDiff(srcPath, tgtPath)
	if err != nil {
		t.Fatalf("ComputeMergeDiff failed: %v", err)
	}

	if len(diff.SourceOnly) != 1 || diff.SourceOnly[0] != "uuid-source" {
		t.Errorf("Expected source-only [uuid-source], got %v", diff.SourceOnly)
	}
	if len(diff.TargetOnly) != 1 || diff.TargetOnly[0] != "uuid-target" {
		t.Errorf("Expected target-only [uuid-target], got %v", diff.TargetOnly)
	}
	if len(diff.Shared) != 1 || diff.Shared[0] != "uuid-shared" {
		t.Errorf("Expected shared [uuid-shared], got %v", diff.Shared)
	}
}

func TestMigrateWorkspace(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "migrate_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	db, _ := sql.Open("sqlite", dbPath)
	db.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")

	uuid := "uuid-to-migrate"
	pe := core.ProtobufEncoder{}
	entry := pe.BuildTrajectoryEntry(uuid, "Title", nil, 1000, 2000, nil)
	pbB64 := base64.StdEncoding.EncodeToString(entry)
	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, pbB64)
	db.Close()

	newWS := "/new/path"
	count, err := MigrateWorkspace(dbPath, newWS)
	if err != nil {
		t.Fatalf("MigrateWorkspace failed: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 migrated conversation, got %d", count)
	}

	// Verify migration
	db, _ = sql.Open("sqlite", dbPath)
	defer db.Close()

	var newPBB64 string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&newPBB64)
	decoded, _ := base64.StdEncoding.DecodeString(newPBB64)
	
	// Check if Field 9 contains the new path hint
	if !strings.Contains(string(decoded), "file:////new/path") {
		// Note: BuildWorkspaceMap might encode /new/path differently
		// Let's check using ExtractWorkspaceHint
		pe := core.ProtobufEncoder{}
		_, innerBlobs := pe.ExtractExistingMetadata(decoded)
		hint := pe.ExtractWorkspaceHint(innerBlobs[uuid])
		if !strings.Contains(hint, "new/path") {
			t.Errorf("Expected hint containing 'new/path', got '%s'", hint)
		}
	}
}

func TestDeleteConversation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "delete_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	db, _ := sql.Open("sqlite", dbPath)
	db.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")

	uuid := "uuid-to-delete"
	pe := core.ProtobufEncoder{}
	entry := pe.BuildTrajectoryEntry(uuid, "Title", nil, 1000, 2000, nil)
	pbB64 := base64.StdEncoding.EncodeToString(entry)
	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, pbB64)

	jsonIdx := `{"version":1,"entries":{"uuid-to-delete":{"title":"Title"}}}`
	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.JsonKey, jsonIdx)
	db.Close()

	err = DeleteConversation(dbPath, uuid)
	if err != nil {
		t.Fatalf("DeleteConversation failed: %v", err)
	}

	// Verify deletion
	db, _ = sql.Open("sqlite", dbPath)
	defer db.Close()

	var newPB string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&newPB)
	if newPB != "" {
		t.Errorf("Expected empty PB index after deletion, got %s", newPB)
	}

	var newJSON string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&newJSON)
	if strings.Contains(newJSON, uuid) {
		t.Errorf("JSON still contains UUID after deletion: %s", newJSON)
	}
}

func TestRenameConversation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "rename_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	db, _ := sql.Open("sqlite", dbPath)
	db.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")

	uuid := "uuid-to-rename"
	pe := core.ProtobufEncoder{}
	entry := pe.BuildTrajectoryEntry(uuid, "Old Title", nil, 1000, 2000, nil)
	pbB64 := base64.StdEncoding.EncodeToString(entry)
	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, pbB64)

	jsonIdx := `{"version":1,"entries":{"uuid-to-rename":{"title":"Old Title"}}}`
	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.JsonKey, jsonIdx)
	db.Close()

	err = RenameConversation(dbPath, uuid, "New Title")
	if err != nil {
		t.Fatalf("RenameConversation failed: %v", err)
	}

	// Verify rename
	db, _ = sql.Open("sqlite", dbPath)
	defer db.Close()

	var newPBB64 string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&newPBB64)
	decoded, _ := base64.StdEncoding.DecodeString(newPBB64)
	titles, _ := pe.ExtractExistingMetadata(decoded)
	if titles[uuid] != "New Title" {
		t.Errorf("Expected PB title 'New Title', got '%s'", titles[uuid])
	}

	var newJSON string
	db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&newJSON)
	if !strings.Contains(newJSON, "New Title") {
		t.Errorf("JSON does not contain 'New Title': %s", newJSON)
	}
}

func TestCreateEmptyDB(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "empty_db_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "empty.vscdb")
	err = CreateEmptyDB(dbPath)
	if err != nil {
		t.Fatalf("CreateEmptyDB failed: %v", err)
	}

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("Empty DB file not created")
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("Failed to open empty DB: %v", err)
	}
	defer db.Close()

	// Check if table exists
	var name string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='ItemTable'").Scan(&name)
	if err != nil {
		t.Errorf("ItemTable not found in empty DB: %v", err)
	}
}

func TestRestoreBackup(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "restore_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	backupPath := filepath.Join(tempDir, "backup.vscdb")

	os.WriteFile(dbPath, []byte("current"), 0644)
	os.WriteFile(backupPath, []byte("backup-data"), 0644)

	safetyPath, err := RestoreBackup(backupPath, dbPath)
	if err != nil {
		t.Fatalf("RestoreBackup failed: %v", err)
	}

	if safetyPath == "" {
		t.Error("Safety backup path should not be empty")
	}

	content, _ := os.ReadFile(dbPath)
	if string(content) != "backup-data" {
		t.Errorf("Expected 'backup-data', got '%s'", string(content))
	}

	if _, err := os.Stat(safetyPath); os.IsNotExist(err) {
		t.Error("Safety backup file not created")
	}
}

func TestScanDatabase_WithPB(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_scan_pb_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	db, _ := sql.Open("sqlite", dbPath)
	db.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")

	pe := core.ProtobufEncoder{}
	entry := pe.BuildTrajectoryEntry("uuid1", "Title 1", nil, 1000, 2000, nil)
	pbB64 := base64.StdEncoding.EncodeToString(entry)

	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, pbB64)
	db.Close()

	snapshot, err := ScanDatabase(dbPath, "PB_TEST", false)
	if err != nil {
		t.Fatalf("ScanDatabase failed: %v", err)
	}

	if snapshot.ConversationCount != 1 {
		t.Errorf("Expected 1 conversation, got %d", snapshot.ConversationCount)
	}
	if snapshot.TitledCount != 1 {
		t.Errorf("Expected 1 titled conversation, got %d", snapshot.TitledCount)
	}
}

func TestScanDatabase(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_scan_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")

	// 1. Create a real SQLite database with the expected schema
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("Failed to create test DB: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE ItemTable (
			key TEXT PRIMARY KEY,
			value TEXT
		);
		INSERT INTO ItemTable (key, value) VALUES ('chat.ChatSessionStore.index', '{"entries": {"id1": {}}}');
	`)
	if err != nil {
		db.Close()
		t.Fatalf("Failed to seed test DB: %v", err)
	}
	db.Close()

	// 2. Scan the database using our new function
	snapshot, err := ScanDatabase(dbPath, "TEST", true)
	if err != nil {
		t.Fatalf("ScanDatabase failed: %v", err)
	}

	if snapshot.Label != "TEST" {
		t.Errorf("Expected label TEST, got %s", snapshot.Label)
	}

	if snapshot.SizeBytes == 0 {
		t.Error("Expected non-zero size")
	}

	if snapshot.JSONEntryCount != 1 {
		t.Errorf("Expected 1 JSON entry, got %d", snapshot.JSONEntryCount)
	}

	if snapshot.ConversationCount != 0 {
		t.Errorf("Expected 0 PB conversations, got %d", snapshot.ConversationCount)
	}
}
