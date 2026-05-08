package core

import "testing"

func TestConstants(t *testing.T) {
	if VERSION != "8.6.1" {
		t.Errorf("Expected VERSION 8.6.1, got %s", VERSION)
	}
	if DB_FILENAME != "state.vscdb" {
		t.Errorf("Expected DB_FILENAME state.vscdb, got %s", DB_FILENAME)
	}
}
