package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverConversations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "conversations_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create mock .pb files with different modification times
	files := []string{"conv1.pb", "conv2.pb", "conv3.pb"}
	for i, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
			t.Fatalf("Failed to write mock file: %v", err)
		}
		// Set distinct modification times
		mtime := time.Now().Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatalf("Failed to set mtime: %v", err)
		}
	}

	// Add a non-pb file
	if err := os.WriteFile(filepath.Join(tempDir, "other.txt"), []byte("data"), 0644); err != nil {
		t.Fatalf("Failed to write other file: %v", err)
	}

	discovered, err := DiscoverConversations(tempDir)
	if err != nil {
		t.Fatalf("DiscoverConversations failed: %v", err)
	}

	if len(discovered) != 3 {
		t.Errorf("Expected 3 conversations, got %d", len(discovered))
	}

	// Verify sorting (newest first)
	if discovered[0] != "conv3" {
		t.Errorf("Expected first conversation to be conv3, got %s", discovered[0])
	}
	if discovered[2] != "conv1" {
		t.Errorf("Expected last conversation to be conv1, got %s", discovered[2])
	}
}
