package db

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

// ScanDatabase connects to the given SQLite database in read-only mode,
// extracts core metrics and returns a DatabaseSnapshot.
func ScanDatabase(dbPath string, label string, isCurrent bool) (core.DatabaseSnapshot, error) {
	snapshot := core.DatabaseSnapshot{
		Path:      dbPath,
		Label:     label,
		IsCurrent: isCurrent,
	}

	info, err := os.Stat(dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			snapshot.Error = "File not found"
			return snapshot, nil
		}
		return snapshot, fmt.Errorf("stat error: %w", err)
	}

	snapshot.SizeBytes = info.Size()
	snapshot.ModifiedAt = info.ModTime()

	db, err := OpenReadOnly(dbPath)
	if err != nil {
		snapshot.Error = fmt.Sprintf("DB error: %v", err)
		return snapshot, nil
	}
	defer db.Close()

	// 1. Get Conversation counts from PB_KEY
	pbCount, titledCount, wsCount, err := getPBMetrics(db)
	if err != nil {
		snapshot.Error = fmt.Sprintf("PB scan error: %v", err)
	} else {
		snapshot.ConversationCount = pbCount
		snapshot.TitledCount = titledCount
		snapshot.WorkspaceCount = wsCount
	}

	// 2. Get JSON entry count from JSON_KEY
	jsonCount, err := getJSONCount(db)
	if err != nil && snapshot.Error == "" {
		snapshot.Error = fmt.Sprintf("JSON scan error: %v", err)
	} else {
		snapshot.JSONEntryCount = jsonCount
	}

	return snapshot, nil
}

// DiscoverBackups finds all recovery backups within the globalStorage directory.
func DiscoverBackups(dbDir string) []string {
	pattern := filepath.Join(dbDir, "state.vscdb.recovery_*")
	matches, _ := filepath.Glob(pattern)

	// Sort by modification time newest first
	sort.Slice(matches, func(i, j int) bool {
		iInfo, _ := os.Stat(matches[i])
		jInfo, _ := os.Stat(matches[j])
		if iInfo == nil || jInfo == nil {
			return false
		}
		return iInfo.ModTime().After(jInfo.ModTime())
	})

	return matches
}

// ScanAll scans the current DB and all available backups.
func ScanAll(currentDBPath string) []core.DatabaseSnapshot {
	var snapshots []core.DatabaseSnapshot

	snCurrent, _ := ScanDatabase(currentDBPath, "CURRENT", true)
	snapshots = append(snapshots, snCurrent)

	dbDir := filepath.Dir(currentDBPath)
	backups := DiscoverBackups(dbDir)

	for _, b := range backups {
		label := filepath.Base(b)
		// Extract label from recovery_TIMESTAMP_REASON
		parts := strings.Split(label, "recovery_")
		if len(parts) > 1 {
			tsParts := strings.Split(parts[1], "_")
			if len(tsParts) > 1 {
				// Try to parse epoch if it's just a timestamp
				// For now, just use the filename parts
				label = fmt.Sprintf("Backup (%s)", tsParts[0])
			}
		}

		sn, _ := ScanDatabase(b, label, false)
		snapshots = append(snapshots, sn)
	}

	return snapshots
}

// CreateBackup creates a timestamped safety copy of the target database.
func CreateBackup(dbPath string, reason string) (string, error) {
	backupPath := fmt.Sprintf("%s.recovery_%d_%s", dbPath, time.Now().Unix(), reason)

	input, err := os.ReadFile(dbPath)
	if err != nil {
		return "", fmt.Errorf("read error: %w", err)
	}

	err = os.WriteFile(backupPath, input, 0644)
	if err != nil {
		return "", fmt.Errorf("write error: %w", err)
	}

	return backupPath, nil
}

// ListConversations extracts all conversations from the PB and JSON indices.
func ListConversations(dbPath string) ([]core.ConversationEntry, error) {
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil, nil
	}

	db, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// 1. Extract PB data
	var pbPayload string
	_ = db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	titles := make(map[string]string)
	innerBlobs := make(map[string][]byte)
	if pbPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(pbPayload); err == nil {
			pe := core.ProtobufEncoder{}
			titles, innerBlobs = pe.ExtractExistingMetadata(decoded)
		}
	}

	// 2. Extract JSON data
	var jsonPayload string
	_ = db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonPayload)
	jsonEntries := make(map[string]interface{})
	if jsonPayload != "" {
		var data struct {
			Entries map[string]interface{} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(jsonPayload), &data); err == nil {
			jsonEntries = data.Entries
		}
	}

	var results []core.ConversationEntry
	pe := core.ProtobufEncoder{}

	// Iterate over PB blobs (primary source)
	for uid, rawInner := range innerBlobs {
		title := titles[uid]
		if title == "" {
			title = "(Untitled)"
		}

		workspaceURI := pe.ExtractWorkspaceHint(rawInner)
		hasTimestamps := pe.HasTimestampFields(rawInner)

		jEntry, jsonSynced := jsonEntries[uid]
		isStale := false
		if jsonSynced {
			if m, ok := jEntry.(map[string]interface{}); ok {
				if stale, ok := m["isStale"].(bool); ok {
					isStale = stale
				}
			}
		}

		results = append(results, core.ConversationEntry{
			UUID:          uid,
			Title:         title,
			WorkspaceURI:  workspaceURI,
			HasTimestamps: hasTimestamps,
			JSONSynced:    jsonSynced,
			IsStale:       isStale,
		})
	}

	return results, nil
}

// MigrateWorkspace rebinds all conversations in the database to a new workspace path.
func MigrateWorkspace(dbPath string, newWorkspacePath string) (int, error) {
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return 0, fmt.Errorf("database not found")
	}

	_, _ = CreateBackup(dbPath, "before_migrate")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return 0, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var pbPayload string
	err = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}

	decoded, err := base64.StdEncoding.DecodeString(pbPayload)
	if err != nil {
		return 0, err
	}

	pe := core.ProtobufEncoder{}
	titles, innerBlobs := pe.ExtractExistingMetadata(decoded)
	wsMap := BuildWorkspaceMap(newWorkspacePath)

	var resultBytes []byte
	count := 0
	for cid, blob := range innerBlobs {
		title := titles[cid]
		if title == "" {
			title = "Conversation " + cid[:8]
		}
		entry := pe.BuildTrajectoryEntry(cid, title, wsMap, time.Now().Unix(), time.Now().Unix(), blob)
		resultBytes = append(resultBytes, entry...)
		count++
	}

	encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
	_, err = tx.Exec("UPDATE ItemTable SET value = ? WHERE key = ?", encodedPB, core.PbKey)
	if err != nil {
		return 0, err
	}

	return count, tx.Commit()
}

// RunRecoveryPipeline executes the full 6-phase recovery process.
func RunRecoveryPipeline(dbPath, convsDir, brainDir string) (core.RecoveryResult, error) {
	var res core.RecoveryResult

	// Phase 0: Backup
	backupPath, err := CreateBackup(dbPath, "before_recovery")
	if err != nil {
		// If DB doesn't exist, we can't back it up, but we can still proceed
		if !strings.Contains(err.Error(), "no such file") && !strings.Contains(err.Error(), "cannot find the file") {
			return res, fmt.Errorf("backup failed: %w", err)
		}
	}
	res.BackupPath = backupPath

	// Phase 1: Discovery
	uuids, err := core.DiscoverConversations(convsDir)
	if err != nil {
		return res, fmt.Errorf("discovery failed: %w", err)
	}

	// Ensure DB exists and has schema
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		if err := CreateEmptyDB(dbPath); err != nil {
			return res, fmt.Errorf("create empty db failed: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return res, err
	}
	defer db.Close()

	// Read existing metadata to preserve titles if possible
	var pbPayload string
	_ = db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	existingTitles := make(map[string]string)
	if pbPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(pbPayload); err == nil {
			pe := core.ProtobufEncoder{}
			existingTitles, _ = pe.ExtractExistingMetadata(decoded)
		}
	}

	// Phase 2-5: Metadata Extraction, Workspace Inference, Index Synthesis
	pe := core.ProtobufEncoder{}
	ap := core.ArtifactParser{}
	var resultBytes []byte
	jsonEntries := make(map[string]interface{})

	for _, uid := range uuids {
		title, _ := ResolveTitle(uid, existingTitles, brainDir, convsDir)
		wsPath := ap.InferWorkspaceFromBrain(uid, brainDir)
		var wsMap map[string]string
		if wsPath != "" {
			wsMap = BuildWorkspaceMap(wsPath)
			res.WorkspacesMapped++
		}

		pbPath := filepath.Join(convsDir, uid+".pb")
		info, _ := os.Stat(pbPath)
		mtime := time.Now().Unix()
		if info != nil {
			mtime = info.ModTime().Unix()
		}

		// Build PB entry
		entry := pe.BuildTrajectoryEntry(uid, title, wsMap, mtime, mtime, nil)
		resultBytes = append(resultBytes, entry...)
		res.ConversationsRebuilt++

		// JSON entry
		jsonEntries[uid] = map[string]interface{}{
			"sessionId":    uid,
			"title":        title,
			"lastModified": mtime * 1000,
			"isStale":      false,
		}
		res.JSONAdded++
	}

	// Phase 6: Atomic Write
	tx, err := db.Begin()
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, encodedPB)
	if err != nil {
		return res, err
	}

	newJSON := map[string]interface{}{
		"version": 1,
		"entries": jsonEntries,
	}
	jsonBytes, _ := json.Marshal(newJSON)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.JsonKey, string(jsonBytes))
	if err != nil {
		return res, err
	}

	err = tx.Commit()
	if err == nil {
		res.Success = true
	}
	return res, err
}

// getPBMetrics extracts counts from the Protobuf trajectorySummaries blob.
func getPBMetrics(db *sql.DB) (int, int, int, error) {
	var pbPayload string
	err := db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, 0, nil
		}
		return 0, 0, 0, err
	}

	if pbPayload == "" {
		return 0, 0, 0, nil
	}

	decoded, err := base64.StdEncoding.DecodeString(pbPayload)
	if err != nil {
		return 0, 0, 0, err
	}

	pe := core.ProtobufEncoder{}
	titles, innerBlobs := pe.ExtractExistingMetadata(decoded)

	total := len(innerBlobs)
	titled := 0
	workspaced := 0

	for uid, blob := range innerBlobs {
		if titles[uid] != "" {
			titled++
		}
		if pe.ExtractWorkspaceHint(blob) != "" {
			workspaced++
		}
	}

	return total, titled, workspaced, nil
}

// getJSONCount returns the number of entries in the ChatSessionStore JSON index.
func getJSONCount(db *sql.DB) (int, error) {
	var jsonPayload string
	err := db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonPayload)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}

	if jsonPayload == "" {
		return 0, nil
	}

	var data struct {
		Entries map[string]interface{} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(jsonPayload), &data); err != nil {
		return 0, err
	}

	return len(data.Entries), nil
}

// RestoreBackup safely restores a backup database over the current live database.
func RestoreBackup(backupPath, targetPath string) (string, error) {
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return "", fmt.Errorf("backup file not found: %s", backupPath)
	}

	var safetyPath string
	if _, err := os.Stat(targetPath); err == nil {
		safetyPath, _ = CreateBackup(targetPath, "before_restore")
	}

	input, err := os.ReadFile(backupPath)
	if err != nil {
		return safetyPath, fmt.Errorf("read backup error: %w", err)
	}

	err = os.WriteFile(targetPath, input, 0644)
	if err != nil {
		return safetyPath, fmt.Errorf("write target error: %w", err)
	}

	return safetyPath, nil
}

// CreateEmptyDB creates a new state.vscdb with the correct schema but empty ItemTable.
func CreateEmptyDB(targetPath string) error {
	db, err := sql.Open("sqlite", targetPath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("CREATE TABLE IF NOT EXISTS ItemTable (key TEXT PRIMARY KEY, value TEXT)")
	return err
}

// DeleteConversation safely removes a single conversation from PB and JSON indices.
func DeleteConversation(dbPath string, convUUID string) error {
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return fmt.Errorf("database not found")
	}

	_, _ = CreateBackup(dbPath, "before_conv_del")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Update JSON
	var jsonPayload string
	err = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonPayload)
	if err == nil && jsonPayload != "" {
		var data struct {
			Version int                    `json:"version"`
			Entries map[string]interface{} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(jsonPayload), &data); err == nil {
			if _, exists := data.Entries[convUUID]; exists {
				delete(data.Entries, convUUID)
				newJSON, _ := json.Marshal(data)
				_, _ = tx.Exec("UPDATE ItemTable SET value = ? WHERE key = ?", string(newJSON), core.JsonKey)
			}
		}
	}

	// 2. Update PB
	var pbPayload string
	err = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	if err == nil && pbPayload != "" {
		decoded, err := base64.StdEncoding.DecodeString(pbPayload)
		if err == nil {
			pe := core.ProtobufEncoder{}
			titles, innerBlobs := pe.ExtractExistingMetadata(decoded)
			if _, exists := innerBlobs[convUUID]; exists {
				var resultBytes []byte
				for cid, blob := range innerBlobs {
					if cid == convUUID {
						continue
					}
					title := titles[cid]
					if title == "" {
						title = "Conversation " + cid[:8]
					}
					entry := pe.BuildTrajectoryEntry(cid, title, nil, time.Now().Unix(), time.Now().Unix(), blob)
					resultBytes = append(resultBytes, entry...)
				}
				encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
				_, _ = tx.Exec("UPDATE ItemTable SET value = ? WHERE key = ?", encodedPB, core.PbKey)
			}
		}
	}

	return tx.Commit()
}

// RenameConversation safely renames a conversation in both JSON and PB indices.
func RenameConversation(dbPath string, convUUID string, newTitle string) error {
	if newTitle == "" {
		return fmt.Errorf("title cannot be empty")
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Update JSON
	var jsonPayload string
	err = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonPayload)
	if err == nil && jsonPayload != "" {
		var data struct {
			Version int                    `json:"version"`
			Entries map[string]interface{} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(jsonPayload), &data); err == nil {
			if entry, exists := data.Entries[convUUID]; exists {
				if m, ok := entry.(map[string]interface{}); ok {
					m["title"] = newTitle
					newJSON, _ := json.Marshal(data)
					_, _ = tx.Exec("UPDATE ItemTable SET value = ? WHERE key = ?", string(newJSON), core.JsonKey)
				}
			}
		}
	}

	// 2. Update PB
	var pbPayload string
	err = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	if err == nil && pbPayload != "" {
		decoded, err := base64.StdEncoding.DecodeString(pbPayload)
		if err == nil {
			pe := core.ProtobufEncoder{}
			titles, innerBlobs := pe.ExtractExistingMetadata(decoded)
			if _, exists := innerBlobs[convUUID]; exists {
				var resultBytes []byte
				for cid, b := range innerBlobs {
					title := titles[cid]
					if cid == convUUID {
						title = newTitle
					}
					if title == "" {
						title = "Conversation " + cid[:8]
					}
					entry := pe.BuildTrajectoryEntry(cid, title, nil, time.Now().Unix(), time.Now().Unix(), b)
					resultBytes = append(resultBytes, entry...)
				}
				encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
				_, _ = tx.Exec("UPDATE ItemTable SET value = ? WHERE key = ?", encodedPB, core.PbKey)
			}
		}
	}

	return tx.Commit()
}

// WorkspaceDiagnostic represents the health of a workspace path link.
type WorkspaceDiagnostic struct {
	URI                string   `json:"uri"`
	DecodedPath        string   `json:"decoded_path"`
	ExistsOnDisk       bool     `json:"exists_on_disk"`
	IsAccessible       bool     `json:"is_accessible"`
	BoundConversations []string `json:"bound_conversations"`
}

// AnalyzeWorkspaces extracts all unique workspace URIs and validates them.
func AnalyzeWorkspaces(dbPath string) ([]WorkspaceDiagnostic, error) {
	convs, err := ListConversations(dbPath)
	if err != nil {
		return nil, err
	}

	wsMap := make(map[string][]string)
	for _, c := range convs {
		if c.WorkspaceURI != "" {
			wsMap[c.WorkspaceURI] = append(wsMap[c.WorkspaceURI], c.UUID)
		}
	}

	var results []WorkspaceDiagnostic
	for uri, uuids := range wsMap {
		decoded := uri
		if strings.HasPrefix(uri, "file:///") {
			raw := strings.TrimPrefix(uri, "file:///")
			// Minimal unescape (should use net/url for full parity if complex)
			decoded = strings.ReplaceAll(raw, "%3A", ":")
			decoded = strings.ReplaceAll(decoded, "%3a", ":")
			decoded = strings.ReplaceAll(decoded, "%20", " ")

			// Simple POSIX/Windows path handling
			if runtime.GOOS != "windows" && !strings.HasPrefix(decoded, "/") {
				decoded = "/" + decoded
			}
		}

		info, err := os.Stat(decoded)
		exists := err == nil && info.IsDir()
		accessible := false
		if exists {
			// Check if we can read the dir
			f, err := os.Open(decoded)
			if err == nil {
				f.Close()
				accessible = true
			}
		}

		results = append(results, WorkspaceDiagnostic{
			URI:                uri,
			DecodedPath:        decoded,
			ExistsOnDisk:       exists,
			IsAccessible:       accessible,
			BoundConversations: uuids,
		})
	}

	return results, nil
}

// BuildWorkspaceMap constructs the standardized map of workspace configuration strings.
func BuildWorkspaceMap(path string) map[string]string {
	pathNormalized := strings.ReplaceAll(path, "\\", "/")
	pathNormalized = strings.TrimSuffix(pathNormalized, "/")

	if runtime.GOOS == "windows" && len(pathNormalized) >= 2 && pathNormalized[1] == ':' {
		pathNormalized = strings.ToLower(string(pathNormalized[0])) + pathNormalized[1:]
	}

	folderName := filepath.Base(pathNormalized)
	if folderName == "." || folderName == "/" {
		folderName = "RecoveredProject"
	}

	// Simple encoding (safe enough for most IDE paths)
	uriPathEncoded := strings.ReplaceAll(pathNormalized, " ", "%20")
	uriEncoded := "file:///" + uriPathEncoded
	uriPlain := "file:///" + pathNormalized

	return map[string]string{
		"path_normalized": pathNormalized,
		"folder_name":     folderName,
		"uri_encoded":     uriEncoded,
		"uri_plain":       uriPlain,
		"corpus":          "vscode-vfs", // Standard for Antigravity IDE
		"git_remote":      "none",
		"branch":          "main",
	}
}

// ResolveTitle determines the best title for a conversation.
func ResolveTitle(convUUID string, existingTitles map[string]string, brainDir, convsDir string) (string, string) {
	// 1. Brain Artifacts (Highest priority)
	ap := core.ArtifactParser{}
	if title := ap.ExtractTitle(convUUID, brainDir); title != "" {
		return title, "brain"
	}

	// 2. Existing DB Title
	if title, exists := existingTitles[convUUID]; exists && title != "" {
		return title, "preserved"
	}

	// 3. Fallback: Timestamp from .pb file
	pbPath := filepath.Join(convsDir, convUUID+".pb")
	if info, err := os.Stat(pbPath); err == nil {
		ts := info.ModTime().Format("2006-01-02 15:04")
		return "Conversation (" + ts + ")", "fallback"
	}

	return "Conversation " + convUUID[:8], "fallback"
}

// ComputeMergeDiff compares two databases and classifies their conversations.
func ComputeMergeDiff(sourcePath, targetPath string) (core.MergeDiff, error) {
	var diff core.MergeDiff

	sourceConvs, err := ListConversations(sourcePath)
	if err != nil {
		return diff, fmt.Errorf("list source: %w", err)
	}
	targetConvs, err := ListConversations(targetPath)
	if err != nil {
		return diff, fmt.Errorf("list target: %w", err)
	}

	sourceMap := make(map[string]core.ConversationEntry)
	for _, c := range sourceConvs {
		sourceMap[c.UUID] = c
	}
	targetMap := make(map[string]core.ConversationEntry)
	for _, c := range targetConvs {
		targetMap[c.UUID] = c
	}

	diff.SourceTotal = len(sourceConvs)
	diff.TargetTotal = len(targetConvs)

	for uuid, sEntry := range sourceMap {
		if tEntry, exists := targetMap[uuid]; exists {
			diff.Shared = append(diff.Shared, uuid)
			diff.SharedEntries = append(diff.SharedEntries, [2]core.ConversationEntry{sEntry, tEntry})
		} else {
			diff.SourceOnly = append(diff.SourceOnly, uuid)
			diff.SourceOnlyEntries = append(diff.SourceOnlyEntries, sEntry)
		}
	}

	for uuid := range targetMap {
		if _, exists := sourceMap[uuid]; !exists {
			diff.TargetOnly = append(diff.TargetOnly, uuid)
		}
	}

	// Sort results for deterministic output
	sort.Strings(diff.SourceOnly)
	sort.Strings(diff.TargetOnly)
	sort.Strings(diff.Shared)

	return diff, nil
}

// ExecuteMerge merges conversations from source into target.
func ExecuteMerge(sourcePath, targetPath string, strategy string) (core.MergeResult, error) {
	var result core.MergeResult
	backupPath, err := CreateBackup(targetPath, "before_merge")
	if err != nil {
		return result, fmt.Errorf("backup failed: %w", err)
	}
	result.BackupPath = backupPath

	// 1. Read source PB + JSON
	sDB, err := OpenReadOnly(sourcePath)
	if err != nil {
		return result, fmt.Errorf("open source: %w", err)
	}
	defer sDB.Close()

	var sPBPayload string
	_ = sDB.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&sPBPayload)
	sTitles := make(map[string]string)
	sBlobs := make(map[string][]byte)
	if sPBPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(sPBPayload); err == nil {
			pe := core.ProtobufEncoder{}
			sTitles, sBlobs = pe.ExtractExistingMetadata(decoded)
		}
	}

	var sJSONPayload string
	_ = sDB.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&sJSONPayload)
	sJSONEntries := make(map[string]interface{})
	if sJSONPayload != "" {
		var data struct {
			Entries map[string]interface{} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(sJSONPayload), &data); err == nil {
			sJSONEntries = data.Entries
		}
	}

	// 2. Open target for read-write
	tDB, err := sql.Open("sqlite", targetPath)
	if err != nil {
		return result, fmt.Errorf("open target: %w", err)
	}
	defer tDB.Close()

	tx, err := tDB.Begin()
	if err != nil {
		return result, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var tPBPayload string
	_ = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&tPBPayload)
	tTitles := make(map[string]string)
	tBlobs := make(map[string][]byte)
	if tPBPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(tPBPayload); err == nil {
			pe := core.ProtobufEncoder{}
			tTitles, tBlobs = pe.ExtractExistingMetadata(decoded)
		}
	}

	var tJSONPayload string
	_ = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&tJSONPayload)
	var tJSONData struct {
		Version int                    `json:"version"`
		Entries map[string]interface{} `json:"entries"`
	}
	tJSONData.Version = 1
	tJSONData.Entries = make(map[string]interface{})
	if tJSONPayload != "" {
		_ = json.Unmarshal([]byte(tJSONPayload), &tJSONData)
	}

	// 3. Merge Logic
	added, updated, skipped := 0, 0, 0
	pe := core.ProtobufEncoder{}

	for cid, sBlob := range sBlobs {
		_, exists := tBlobs[cid]
		if !exists {
			tBlobs[cid] = sBlob
			tTitles[cid] = sTitles[cid]
			if tTitles[cid] == "" {
				tTitles[cid] = "Merged " + cid[:8]
			}
			if sEntry, ok := sJSONEntries[cid]; ok {
				tJSONData.Entries[cid] = sEntry
			} else {
				tJSONData.Entries[cid] = map[string]interface{}{
					"sessionId":    cid,
					"title":        tTitles[cid],
					"lastModified": time.Now().Unix() * 1000,
					"isStale":      false,
				}
			}
			added++
		} else if strategy == "overwrite" {
			tBlobs[cid] = sBlob
			if sTitles[cid] != "" {
				tTitles[cid] = sTitles[cid]
			}
			if sEntry, ok := sJSONEntries[cid]; ok {
				tJSONData.Entries[cid] = sEntry
			}
			updated++
		} else {
			skipped++
		}
	}

	// 4. Rebuild PB
	var resultBytes []byte
	for cid, blob := range tBlobs {
		title := tTitles[cid]
		if title == "" {
			title = "Conversation " + cid[:8]
		}
		entry := pe.BuildTrajectoryEntry(cid, title, nil, time.Now().Unix(), time.Now().Unix(), blob)
		resultBytes = append(resultBytes, entry...)
	}

	encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, encodedPB)
	if err != nil {
		return result, fmt.Errorf("write pb: %w", err)
	}

	newJSON, _ := json.Marshal(tJSONData)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.JsonKey, string(newJSON))
	if err != nil {
		return result, fmt.Errorf("write json: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit: %w", err)
	}

	result.Success = true
	result.Added = added
	result.Updated = updated
	result.Skipped = skipped
	return result, nil
}

// ExecuteSelectiveMerge cherry-pick merges specific conversation UUIDs.
func ExecuteSelectiveMerge(sourcePath, targetPath string, selectedUUIDs []string, strategy string) (core.MergeResult, error) {
	var result core.MergeResult
	if len(selectedUUIDs) == 0 {
		result.Success = true
		return result, nil
	}

	backupPath, err := CreateBackup(targetPath, "before_merge")
	if err != nil {
		return result, fmt.Errorf("backup failed: %w", err)
	}
	result.BackupPath = backupPath

	// 1. Read source PB + JSON
	sDB, err := OpenReadOnly(sourcePath)
	if err != nil {
		return result, fmt.Errorf("open source: %w", err)
	}
	defer sDB.Close()

	var sPBPayload string
	_ = sDB.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&sPBPayload)
	sTitles := make(map[string]string)
	sBlobs := make(map[string][]byte)
	if sPBPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(sPBPayload); err == nil {
			pe := core.ProtobufEncoder{}
			sTitles, sBlobs = pe.ExtractExistingMetadata(decoded)
		}
	}

	var sJSONPayload string
	_ = sDB.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&sJSONPayload)
	sJSONEntries := make(map[string]interface{})
	if sJSONPayload != "" {
		var data struct {
			Entries map[string]interface{} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(sJSONPayload), &data); err == nil {
			sJSONEntries = data.Entries
		}
	}

	// 2. Open target for read-write
	tDB, err := sql.Open("sqlite", targetPath)
	if err != nil {
		return result, fmt.Errorf("open target: %w", err)
	}
	defer tDB.Close()

	tx, err := tDB.Begin()
	if err != nil {
		return result, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var tPBPayload string
	_ = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&tPBPayload)
	tTitles := make(map[string]string)
	tBlobs := make(map[string][]byte)
	if tPBPayload != "" {
		if decoded, err := base64.StdEncoding.DecodeString(tPBPayload); err == nil {
			pe := core.ProtobufEncoder{}
			tTitles, tBlobs = pe.ExtractExistingMetadata(decoded)
		}
	}

	var tJSONPayload string
	_ = tx.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&tJSONPayload)
	var tJSONData struct {
		Version int                    `json:"version"`
		Entries map[string]interface{} `json:"entries"`
	}
	tJSONData.Version = 1
	tJSONData.Entries = make(map[string]interface{})
	if tJSONPayload != "" {
		_ = json.Unmarshal([]byte(tJSONPayload), &tJSONData)
	}

	// 3. Merge Logic
	added, updated, skipped := 0, 0, 0
	pe := core.ProtobufEncoder{}
	selectedSet := make(map[string]bool)
	for _, u := range selectedUUIDs {
		selectedSet[u] = true
	}

	for cid, sBlob := range sBlobs {
		if !selectedSet[cid] {
			continue
		}

		_, exists := tBlobs[cid]
		if !exists {
			tBlobs[cid] = sBlob
			tTitles[cid] = sTitles[cid]
			if tTitles[cid] == "" {
				tTitles[cid] = "Merged " + cid[:8]
			}
			if sEntry, ok := sJSONEntries[cid]; ok {
				tJSONData.Entries[cid] = sEntry
			} else {
				tJSONData.Entries[cid] = map[string]interface{}{
					"sessionId":    cid,
					"title":        tTitles[cid],
					"lastModified": time.Now().Unix() * 1000,
					"isStale":      false,
				}
			}
			added++
		} else if strategy == "overwrite" {
			tBlobs[cid] = sBlob
			if sTitles[cid] != "" {
				tTitles[cid] = sTitles[cid]
			}
			if sEntry, ok := sJSONEntries[cid]; ok {
				tJSONData.Entries[cid] = sEntry
			}
			updated++
		} else {
			skipped++
		}
	}

	// 4. Rebuild PB
	var resultBytes []byte
	for cid, blob := range tBlobs {
		title := tTitles[cid]
		if title == "" {
			title = "Conversation " + cid[:8]
		}
		entry := pe.BuildTrajectoryEntry(cid, title, nil, time.Now().Unix(), time.Now().Unix(), blob)
		resultBytes = append(resultBytes, entry...)
	}

	encodedPB := base64.StdEncoding.EncodeToString(resultBytes)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, encodedPB)
	if err != nil {
		return result, fmt.Errorf("write pb: %w", err)
	}

	newJSON, _ := json.Marshal(tJSONData)
	_, err = tx.Exec("INSERT OR REPLACE INTO ItemTable (key, value) VALUES (?, ?)", core.JsonKey, string(newJSON))
	if err != nil {
		return result, fmt.Errorf("write json: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit: %w", err)
	}

	result.Success = true
	result.Added = added
	result.Updated = updated
	result.Skipped = skipped
	return result, nil
}
