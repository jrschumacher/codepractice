package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jrschumacher/codepractice/internal/agent"
	"github.com/jrschumacher/codepractice/internal/config"
	"github.com/jrschumacher/codepractice/internal/session"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "codepractice",
	Short: "Interview coding practice CLI",
	Long:  `A language-agnostic CLI tool that helps engineers practice coding problems under timed conditions.`,
	RunE:  runChatLoop,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(historyCmd)
	rootCmd.AddCommand(languagesCmd)
}

func runChatLoop(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	_ = cfg // Will use later for AI

	// Create AI agent
	ai, err := agent.New()
	if err != nil {
		return fmt.Errorf("failed to create AI agent: %w", err)
	}

	// Track hint level for progressive hints
	hintLevel := 0

	// Try to load existing session
	var sess *session.Session
	if session.Exists() {
		sess, err = session.Load()
		if err != nil {
			return fmt.Errorf("failed to load session: %w", err)
		}
		fmt.Printf("[codepractice] Session loaded: %s | %s | %s\n", sess.Pattern, sess.Difficulty, sess.Language)
	} else {
		fmt.Println("[codepractice] No active session")
		fmt.Println("Run 'codepractice new' to start a new session, or enter a session directory.")
	}

	// Start chat loop
	reader := bufio.NewReader(os.Stdin)
	for {
		// Show prompt
		if sess != nil {
			fmt.Printf("\n[codepractice] %s | %s\n> ", sess.Pattern, sess.TimeLimit)
		} else {
			fmt.Print("\n> ")
		}

		// Read input
		input, err := reader.ReadString('\n')
		if err != nil {
			break // EOF or error
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		// Handle built-in commands
		switch strings.ToLower(input) {
		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return nil
		case "status":
			if sess != nil {
				fmt.Printf("Session: %s\n", sess.ID)
				fmt.Printf("Pattern: %s\n", sess.Pattern)
				fmt.Printf("Difficulty: %s\n", sess.Difficulty)
				fmt.Printf("Language: %s\n", sess.Language)
				fmt.Printf("Time Limit: %s\n", sess.TimeLimit)
				fmt.Printf("Directory: %s\n", sess.Dir)
			} else {
				fmt.Println("No active session")
			}
		case "hint":
			if sess == nil {
				fmt.Println("No active session. Start one with 'codepractice new'")
			} else {
				hintLevel++
				if hintLevel > 3 {
					hintLevel = 3
				}
				problemDesc, err := loadProblemDescription(sess.Dir)
				if err != nil {
					fmt.Printf("Error loading problem: %v\n", err)
					continue
				}
				fmt.Printf("\n[Getting hint level %d...]\n\n", hintLevel)
				hint, err := ai.GetHint(context.Background(), problemDesc, hintLevel, "")
				if err != nil {
					fmt.Printf("Error getting hint: %v\n", err)
				} else {
					fmt.Println(hint)
				}
			}
		case "done":
			if sess == nil {
				fmt.Println("No active session")
			} else {
				// TODO: Run tests, complete session
				fmt.Println("[Session completion will go here]")
			}
		case "giveup":
			if sess == nil {
				fmt.Println("No active session")
			} else {
				// TODO: Give up flow
				fmt.Println("[Give up flow will go here]")
			}
		case "help", "?":
			printHelp()
		default:
			// Chat with AI
			fmt.Println()
			ctx := context.Background()
			var response string
			var aiErr error

			if sess != nil {
				// Load problem context for better assistance
				problemDesc, err := loadProblemDescription(sess.Dir)
				if err == nil && problemDesc != "" {
					systemPrompt := fmt.Sprintf(`You are a coding mentor helping with an interview practice problem.
The user is working on a %s problem in %s.

Problem:
%s

Guidelines:
- Help the user think through the problem without giving away the solution
- Answer clarifying questions about the problem
- If they ask for hints, guide them progressively
- Encourage them to try their own solutions first`, sess.Pattern, sess.Language, problemDesc)
					response, aiErr = ai.ChatWithSystem(ctx, systemPrompt, input)
				} else {
					response, aiErr = ai.Chat(ctx, input)
				}
			} else {
				response, aiErr = ai.Chat(ctx, input)
			}

			if aiErr != nil {
				fmt.Printf("Error: %v\n", aiErr)
			} else {
				fmt.Println(response)
			}
		}
	}

	return nil
}

// loadProblemDescription reads the problem.md file from a session directory
func loadProblemDescription(sessionDir string) (string, error) {
	problemPath := filepath.Join(sessionDir, "problem.md")
	data, err := os.ReadFile(problemPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func printHelp() {
	fmt.Println()
	fmt.Println(`Available commands:
  hint     - Get a progressive hint
  status   - Show current session status
  done     - End session and run tests
  giveup   - Abandon the current session
  exit     - Exit the chat interface
  help     - Show this help message

Or just type to chat with the AI assistant.`)
	fmt.Println()
}
