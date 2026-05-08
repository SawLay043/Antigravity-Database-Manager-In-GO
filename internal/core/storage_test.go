package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadWriteStorage(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "storage_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	storagePath := filepath.Join(tempDir, "storage.json")
	data := map[string]interface{}{
		"key1": "value1",
		"key2": 2.0,
		"key3": map[string]interface{}{
			"subkey1": true,
		},
	}

	backupPath, err := WriteStorage(storagePath, data, "test")
	if err != nil {
		t.Fatalf("WriteStorage failed: %v", err)
	}
	if backupPath == "" {
		t.Error("Backup path should not be empty")
	}

	readData, err := ReadStorage(storagePath)
	if err != nil {
		t.Fatalf("ReadStorage failed: %v", err)
	}

	if readData["key1"] != "value1" {
		t.Errorf("Expected value1, got %v", readData["key1"])
	}
	if readData["key2"] != 2.0 {
		t.Errorf("Expected 2.0, got %v", readData["key2"])
	}
}

func TestFlattenKeys(t *testing.T) {
	data := map[string]interface{}{
		"a": map[string]interface{}{
			"b": 1.0,
			"c": "text",
		},
		"d": []interface{}{1.0, 2.0},
		"e": true,
	}

	entries := FlattenKeys(data, "")
	if len(entries) != 5 { // a, a.b, a.c, d, e
		t.Errorf("Expected 5 entries, got %d", len(entries))
	}

	// Verify sorting and hierarchy
	if entries[0].Key != "a" || entries[1].Key != "a.b" || entries[2].Key != "a.c" {
		t.Errorf("Unexpected entry order or keys: %s, %s, %s", entries[0].Key, entries[1].Key, entries[2].Key)
	}
}

func TestPatchAndDeleteKey(t *testing.T) {
	data := map[string]interface{}{
		"settings": map[string]interface{}{
			"theme": "dark",
		},
	}

	// Patch
	data, err := PatchKey(data, "settings.theme", "light")
	if err != nil {
		t.Fatalf("PatchKey failed: %v", err)
	}
	if data["settings"].(map[string]interface{})["theme"] != "light" {
		t.Error("Patch failed to update value")
	}

	// Patch with coercion
	data, _ = PatchKey(data, "settings.enabled", "true")
	if data["settings"].(map[string]interface{})["enabled"] != true {
		t.Errorf("Expected bool true, got %T %v", data["settings"].(map[string]interface{})["enabled"], data["settings"].(map[string]interface{})["enabled"])
	}

	// Delete
	data, err = DeleteKey(data, "settings.theme")
	if err != nil {
		t.Fatalf("DeleteKey failed: %v", err)
	}
	if _, exists := data["settings"].(map[string]interface{})["theme"]; exists {
		t.Error("Delete failed to remove key")
	}
}
