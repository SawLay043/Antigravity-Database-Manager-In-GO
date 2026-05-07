package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agmercium",
	Short: "Agmercium Antigravity IDE Database Manager",
	Long: `A production-ready utility to manage the internal SQLite
databases used by the Google Antigravity IDE. Ported from Python to Go.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior: launch TUI if no args
		if len(args) == 0 {
			fmt.Println("Launching TUI... (Not yet implemented)")
			return
		}
		cmd.Help()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
