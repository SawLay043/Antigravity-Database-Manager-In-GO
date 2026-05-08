package cli

import (
	"fmt"
	"os"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agmercium",
	Short: "Agmercium Antigravity IDE Database Manager",
	Long: `A production-ready utility to manage the internal SQLite
databases used by the Google Antigravity IDE. Ported from Python to Go.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior: launch TUI if no args
		p := tea.NewProgram(tui.InitialModel())
		if _, err := p.Run(); err != nil {
			fmt.Printf("Alas, there's been an error: %v", err)
			os.Exit(1)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	cobra.MousetrapHelpText = "" // Optional: customize the help text
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
