package cli

import (
	"fmt"

	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/env"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan and report on the current database and environment",
	Run: func(cmd *cobra.Command, args []string) {
		dbPath := env.GetAntigravityDBPath()
		fmt.Printf("Scanning Antigravity Environment...\n")
		fmt.Printf("Database Path: %s\n", dbPath)

		snapshot, err := db.ScanDatabase(dbPath, "CURRENT", true)
		if err != nil {
			fmt.Printf("Error scanning database: %v\n", err)
			return
		}

		if snapshot.Error != "" {
			fmt.Printf("Database Status: ERROR (%s)\n", snapshot.Error)
		} else {
			fmt.Printf("Database Status: OK\n")
			fmt.Printf("Size: %.2f MB\n", float64(snapshot.SizeBytes)/(1024*1024))
			fmt.Printf("Conversations: %d\n", snapshot.ConversationCount)
			fmt.Printf("Titled: %d\n", snapshot.TitledCount)
			fmt.Printf("Workspaces: %d\n", snapshot.WorkspaceCount)
			fmt.Printf("JSON Entries: %d\n", snapshot.JSONEntryCount)
		}
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
