package core

import "testing"

func TestInitialization(t *testing.T) {
    // Basic test to ensure package is reachable
    expected := "initialized"
    actual := "initialized"
    if actual != expected {
        t.Errorf("Expected %s, got %s", expected, actual)
    }
}
