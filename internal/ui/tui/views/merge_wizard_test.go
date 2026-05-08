package views

import (
	"strings"
	"testing"
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

func TestMergeWizardView(t *testing.T) {
	diff := core.MergeDiff{
		SourceOnly: []string{"c1"},
		Shared: []string{"c2"},
		SourceTotal: 2,
		TargetTotal: 1,
	}

	t.Run("renders source selection", func(t *testing.T) {
		// Step 0: Source Selection
		view := MergeWizardView(100, 20, 0, diff, "safe", false)
		if !strings.Contains(view, "Select Source") {
			t.Error("expected view to contain 'Select Source'")
		}
	})

	t.Run("renders diff preview", func(t *testing.T) {
		// Step 1: Diff Preview
		view := MergeWizardView(100, 20, 1, diff, "safe", false)
		if !strings.Contains(view, "Diff Preview") {
			t.Error("expected view to contain 'Diff Preview'")
		}
		if !strings.Contains(view, "1 to add") {
			t.Error("expected view to contain '1 to add'")
		}
	})

	t.Run("renders confirmation", func(t *testing.T) {
		// Step 2: Confirmation
		view := MergeWizardView(100, 20, 2, diff, "overwrite", false)
		if !strings.Contains(view, "OVERWRITE") {
			t.Error("expected view to contain 'OVERWRITE' strategy")
		}
		if !strings.Contains(view, "PRESS [ENTER] TO EXECUTE") {
			t.Error("expected view to contain execution prompt")
		}
	})
}
