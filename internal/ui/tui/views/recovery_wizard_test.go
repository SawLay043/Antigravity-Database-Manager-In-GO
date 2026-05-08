package views

import (
	"strings"
	"testing"
)

func TestRecoveryWizardView(t *testing.T) {
	phases := []string{"Phase 1: Init", "Phase 2: Extract", "Phase 3: Rebuild"}

	t.Run("renders pending phases", func(t *testing.T) {
		view := RecoveryWizardView(100, 20, 0, phases, "", "~", true)
		if !strings.Contains(view, "Phase 1: Init") {
			t.Error("expected view to contain phase 1")
		}
		if !strings.Contains(view, "[~]") {
			t.Error("expected view to mark current phase as in-progress")
		}
		if !strings.Contains(view, "[ ]") {
			t.Error("expected view to mark future phases as pending")
		}
	})

	t.Run("renders completed phases", func(t *testing.T) {
		view := RecoveryWizardView(100, 20, 1, phases, "", "...", true)
		if !strings.Contains(view, "[✓]") { // Assuming theme.Icons.Check is ✓
			t.Error("expected view to mark past phases as completed")
		}
	})

	t.Run("renders results when finished", func(t *testing.T) {
		results := "Recovery successful: 10 convs"
		view := RecoveryWizardView(100, 20, 3, phases, results, "", true)
		if !strings.Contains(view, "Results:") {
			t.Error("expected view to contain Results header")
		}
		if !strings.Contains(view, "10 convs") {
			t.Error("expected view to contain results text")
		}
	})

	t.Run("renders animation frame", func(t *testing.T) {
		view := RecoveryWizardView(100, 20, 1, phases, "", "⠋", true)
		if !strings.Contains(view, "⠋") {
			t.Error("expected view to contain animation frame for current phase")
		}
	})

	t.Run("renders confirmation step", func(t *testing.T) {
		view := RecoveryWizardView(100, 20, 0, phases, "", "", false)
		if !strings.Contains(view, "PRESS [ENTER] TO START RECOVERY") {
			t.Error("expected view to prompt for confirmation")
		}
	})
}
