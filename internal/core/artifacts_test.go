package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractTitle(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "brain_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	convUUID := "test-uuid"
	targetDir := filepath.Join(tempDir, convUUID)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatalf("Failed to create target dir: %v", err)
	}

	parser := &ArtifactParser{BrainDir: tempDir}

	// Test case 1: task.md exists with heading
	taskContent := "# Expected Title\nSome content"
	if err := os.WriteFile(filepath.Join(targetDir, "task.md"), []byte(taskContent), 0644); err != nil {
		t.Fatalf("Failed to write task.md: %v", err)
	}
	if title := parser.ExtractTitle(convUUID); title != "Expected Title" {
		t.Errorf("Expected 'Expected Title', got '%s'", title)
	}

	// Test case 2: priority check (task.md vs implementation_plan.md)
	// Currently task.md is first in TitleArtifactFiles.
	planContent := "# Plan Title"
	if err := os.WriteFile(filepath.Join(targetDir, "implementation_plan.md"), []byte(planContent), 0644); err != nil {
		t.Fatalf("Failed to write implementation_plan.md: %v", err)
	}
	if title := parser.ExtractTitle(convUUID); title != "Expected Title" {
		t.Errorf("Expected 'Expected Title' from task.md to win over implementation_plan.md, got '%s'", title)
	}
}

func TestInferWorkspace(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "brain_ws_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	convUUID := "ws-uuid"
	targetDir := filepath.Join(tempDir, convUUID)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatalf("Failed to create target dir: %v", err)
	}

	// Mock .md file with file:/// URIs
	// Using a path that exists relative to tempDir
	projectPath := filepath.Join(tempDir, "my-project")
	if err := os.MkdirAll(projectPath, 0755); err != nil {
		t.Fatalf("Failed to create project path: %v", err)
	}
	
	// Standard file URIs have three slashes
	uri := "file:///" + filepath.ToSlash(projectPath) + "/main.go"

	mdContent := "Here is a file: " + uri
	if err := os.WriteFile(filepath.Join(targetDir, "notes.md"), []byte(mdContent), 0644); err != nil {
		t.Fatalf("Failed to write notes.md: %v", err)
	}

	// Mock a .git dir to trigger root detection
	gitDir := filepath.Join(projectPath, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("Failed to create .git dir: %v", err)
	}

	parser := &ArtifactParser{BrainDir: tempDir}
	ws := parser.InferWorkspaceFromBrain(convUUID)

	if !strings.EqualFold(ws, projectPath) {
		t.Errorf("Expected workspace %s, got %s", projectPath, ws)
	}
}
