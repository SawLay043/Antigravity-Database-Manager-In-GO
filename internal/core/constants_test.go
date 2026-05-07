package core

import "testing"

func TestConstants(t *testing.T) {
	if Version != "8.6.1" {
		t.Errorf("Expected Version 8.6.1, got %s", Version)
	}
	if DbFilename != "state.vscdb" {
		t.Errorf("Expected DbFilename state.vscdb, got %s", DbFilename)
	}
}
