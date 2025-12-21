package cmd

import (
	"fmt"

	"github.com/jrschumacher/codepractice/internal/languages"
	"github.com/spf13/cobra"
)

var languagesCmd = &cobra.Command{
	Use:   "languages",
	Short: "List available languages",
	Long:  `Display all available programming languages for practice sessions.`,
	RunE:  runLanguages,
}

func runLanguages(cmd *cobra.Command, args []string) error {
	fmt.Println("Available languages:")
	fmt.Println()

	fmt.Println("Built-in languages:")
	for _, driver := range languages.All() {
		fmt.Printf("  %-12s (%s)\n", driver.Name(), driver.Extension())
	}

	fmt.Println("\nPlugin languages (~/.codepractice/languages/):")
	fmt.Println("  (none installed)")

	fmt.Println("\nTo add a custom language, create a markdown file in ~/.codepractice/languages/")
	fmt.Println("Example: ~/.codepractice/languages/kotlin.md")

	return nil
}
