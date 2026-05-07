package core

import (
	"encoding/json"
	"testing"
	"time"
)

func TestModelsJSON(t *testing.T) {
	now := time.Now()
	snapshot := DatabaseSnapshot{
		Path:       "/path/to/db",
		ModifiedAt: now,
		IsCurrent:  true,
	}

	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("Failed to marshal snapshot: %v", err)
	}

	var decoded DatabaseSnapshot
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal snapshot: %v", err)
	}

	if decoded.Path != snapshot.Path {
		t.Errorf("Expected path %s, got %s", snapshot.Path, decoded.Path)
	}

	// Time precision might vary after JSON marshaling (usually truncated to nearest ms or s depending on implementation)
	// But for our purposes, comparing the Unix timestamps is enough
	if decoded.ModifiedAt.Unix() != snapshot.ModifiedAt.Unix() {
		t.Errorf("Expected ModifiedAt %v, got %v", snapshot.ModifiedAt.Unix(), decoded.ModifiedAt.Unix())
	}
}
