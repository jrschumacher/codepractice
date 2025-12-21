package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var languagesCmd = &cobra.Command{
	Use:   "languages",
	Short: "List available languages",
	Long:  `Display all available programming languages for practice sessions.`,
	RunE:  runLanguages,
}

func runLanguages(cmd *cobra.Command, args []string) error {
	fmt.Println("Available languages:\n")

	fmt.Println("Core languages (built-in):")
	fmt.Println("  go          - Go")
	fmt.Println("  python      - Python")
	fmt.Println("  javascript  - JavaScript")
	fmt.Println("  rust        - Rust")

	fmt.Println("\nPlugin languages (~/.codepractice/languages/):")
	fmt.Println("  (none installed)")

	fmt.Println("\nTo add a custom language, create a markdown file in ~/.codepractice/languages/")
	fmt.Println("Example: ~/.codepractice/languages/kotlin.md")

	return nil
}
