package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show session history",
	Long:  `Display a list of past practice sessions with their results.`,
	RunE:  runHistory,
}

func runHistory(cmd *cobra.Command, args []string) error {
	fmt.Println("Session history coming soon...")
	fmt.Println("\nThis will show:")
	fmt.Println("  - Past sessions with pattern, difficulty, language")
	fmt.Println("  - Time taken and test results")
	fmt.Println("  - Hints used and confidence ratings")
	return nil
}
