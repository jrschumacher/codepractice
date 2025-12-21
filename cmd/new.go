package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/jrschumacher/codepractice/internal/agent"
	"github.com/jrschumacher/codepractice/internal/languages"
	"github.com/jrschumacher/codepractice/internal/session"
	"github.com/spf13/cobra"
)

var (
	flagPattern    string
	flagDifficulty string
	flagLanguage   string
	flagTimeLimit  string
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Start a new practice session",
	Long:  `Start a new coding practice session. If no flags are provided, an interactive form will be shown.`,
	RunE:  runNew,
}

func init() {
	newCmd.Flags().StringVarP(&flagPattern, "pattern", "p", "", "Problem pattern (hashmap, sliding_window, two_pointers, etc.)")
	newCmd.Flags().StringVarP(&flagDifficulty, "difficulty", "d", "", "Difficulty level (easy, medium, hard)")
	newCmd.Flags().StringVarP(&flagLanguage, "language", "l", "", "Programming language (go, python, javascript, rust)")
	newCmd.Flags().StringVarP(&flagTimeLimit, "time", "t", "25m", "Time limit for the session")
}

func runNew(cmd *cobra.Command, args []string) error {
	// Check if we're already in a session directory
	if session.Exists() {
		return fmt.Errorf("this directory already contains a session.\nUse --dir to specify a different location, or run 'codepractice' to resume")
	}

	pattern := flagPattern
	difficulty := flagDifficulty
	language := flagLanguage
	timeLimit := flagTimeLimit

	// If any required field is missing, show interactive form
	if pattern == "" || difficulty == "" || language == "" {
		var err error
		pattern, difficulty, language, timeLimit, err = showNewSessionForm(pattern, difficulty, language, timeLimit)
		if err != nil {
			return err
		}
	}

	// Create the session
	sess, err := session.New(pattern, difficulty, language, timeLimit)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	fmt.Printf("\n✓ Session created: %s\n", sess.ID)
	fmt.Printf("  Directory: %s\n", sess.Dir)
	fmt.Printf("  Pattern: %s | Difficulty: %s | Language: %s | Time: %s\n\n", pattern, difficulty, language, timeLimit)

	// Generate problem using AI
	fmt.Print("Generating problem...")
	ai, err := agent.New()
	if err != nil {
		return fmt.Errorf("failed to create AI agent: %w", err)
	}

	ctx := context.Background()

	// Generate problem description
	_, problemMD, err := ai.GenerateProblem(ctx, pattern, difficulty, language)
	if err != nil {
		fmt.Println(" failed!")
		return fmt.Errorf("failed to generate problem: %w", err)
	}
	fmt.Print(" done!\n")

	// Write problem.md
	problemPath := filepath.Join(sess.Dir, "problem.md")
	if err := os.WriteFile(problemPath, []byte(problemMD), 0644); err != nil {
		return fmt.Errorf("failed to write problem.md: %w", err)
	}

	// Get language driver for file extension
	driver := languages.Get(language)
	if driver == nil {
		return fmt.Errorf("unsupported language: %s", language)
	}
	ext := driver.Extension()
	solutionFile := "solution" + ext
	testFile := "solution_test" + ext

	// Generate solution stub
	fmt.Print("Generating solution stub...")
	solutionStub, err := ai.GenerateSolutionStub(ctx, problemMD, language)
	if err != nil {
		fmt.Println(" failed!")
		fmt.Println("Using default stub instead.")
		solutionStub = driver.SolutionStub()
	} else {
		fmt.Print(" done!\n")
	}
	solutionPath := filepath.Join(sess.Dir, solutionFile)
	if err := os.WriteFile(solutionPath, []byte(solutionStub), 0644); err != nil {
		return fmt.Errorf("failed to write solution: %w", err)
	}

	// Generate tests (pass solution stub so tests match function signatures)
	fmt.Print("Generating tests...")
	tests, err := ai.GenerateTests(ctx, problemMD, solutionStub, language)
	if err != nil {
		fmt.Println(" failed!")
		fmt.Println("Using default test stub instead.")
		tests = driver.TestStub()
	} else {
		fmt.Print(" done!\n")
	}
	testPath := filepath.Join(sess.Dir, testFile)
	if err := os.WriteFile(testPath, []byte(tests), 0644); err != nil {
		return fmt.Errorf("failed to write tests: %w", err)
	}

	// Validate generated code and self-heal if needed
	fmt.Print("Validating...")
	validated := false
	for attempt := 1; attempt <= 3; attempt++ {
		buildErr := validateBuild(sess.Dir, driver)
		if buildErr == nil {
			fmt.Println(" valid!")
			validated = true
			break
		}

		if attempt < 3 {
			fmt.Printf(" fixing (attempt %d)...", attempt)

			// Read current files
			solCode, _ := os.ReadFile(solutionPath)
			testCode, _ := os.ReadFile(testPath)
			allCode := fmt.Sprintf("=== %s ===\n%s\n\n=== %s ===\n%s", solutionFile, solCode, testFile, testCode)

			// Ask AI to fix
			fixedCode, fixErr := ai.FixCode(ctx, allCode, buildErr.Error(), language)
			if fixErr != nil {
				continue
			}

			// Parse and write fixed files
			if err := writeFixedCode(sess.Dir, solutionFile, testFile, fixedCode); err != nil {
				continue
			}
		} else {
			fmt.Println(" validation failed after 3 attempts")
			fmt.Println("You may need to fix the generated code manually.")
		}
	}

	fmt.Println("\nFiles created:")
	fmt.Println("  - problem.md")
	fmt.Printf("  - %s\n", solutionFile)
	fmt.Printf("  - %s\n", testFile)
	if validated {
		fmt.Println("\nCode validated successfully!")
	}
	fmt.Println("\nRun 'codepractice' in the session directory to start practicing!")

	return nil
}

func showNewSessionForm(defaultPattern, defaultDifficulty, defaultLanguage, defaultTime string) (pattern, difficulty, language, timeLimit string, err error) {
	// Set defaults
	if defaultPattern == "" {
		defaultPattern = "hashmap"
	}
	if defaultDifficulty == "" {
		defaultDifficulty = "medium"
	}
	if defaultLanguage == "" {
		defaultLanguage = "go"
	}
	if defaultTime == "" {
		defaultTime = "25m"
	}

	pattern = defaultPattern
	difficulty = defaultDifficulty
	language = defaultLanguage
	timeLimit = defaultTime

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Pattern").
				Description("Select the problem pattern to practice").
				Options(
					huh.NewOption("Hash Map", "hashmap"),
					huh.NewOption("Sliding Window", "sliding_window"),
					huh.NewOption("Two Pointers", "two_pointers"),
					huh.NewOption("BFS/DFS", "bfs_dfs"),
					huh.NewOption("Intervals", "intervals"),
					huh.NewOption("Dynamic Programming", "dynamic_programming"),
				).
				Value(&pattern),

			huh.NewSelect[string]().
				Title("Difficulty").
				Description("Select the difficulty level").
				Options(
					huh.NewOption("Easy", "easy"),
					huh.NewOption("Medium", "medium"),
					huh.NewOption("Hard", "hard"),
				).
				Value(&difficulty),

			huh.NewSelect[string]().
				Title("Language").
				Description("Select your programming language").
				Options(
					huh.NewOption("Go", "go"),
					huh.NewOption("Python", "python"),
					huh.NewOption("JavaScript", "javascript"),
					huh.NewOption("Rust", "rust"),
				).
				Value(&language),

			huh.NewInput().
				Title("Time Limit").
				Description("How long do you have? (e.g., 25m, 1h)").
				Value(&timeLimit),
		),
	)

	err = form.Run()
	if err != nil {
		return "", "", "", "", err
	}

	return pattern, difficulty, language, timeLimit, nil
}

// validateBuild runs the language's build command in the session directory
func validateBuild(sessionDir string, driver languages.Driver) error {
	buildCmd := driver.BuildCommand()
	if buildCmd == "" {
		return nil // No build command, assume valid
	}

	parts := strings.Fields(buildCmd)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = sessionDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", string(output))
	}
	return nil
}

// writeFixedCode parses AI-fixed code and writes to files
// Expected format:
// === solution.go ===
// <code>
// === solution_test.go ===
// <code>
func writeFixedCode(sessionDir, solutionFile, testFile, fixedCode string) error {
	// Try to parse the fixed code into two files
	solMarker := fmt.Sprintf("=== %s ===", solutionFile)
	testMarker := fmt.Sprintf("=== %s ===", testFile)

	solIdx := strings.Index(fixedCode, solMarker)
	testIdx := strings.Index(fixedCode, testMarker)

	if solIdx == -1 || testIdx == -1 {
		// AI didn't use the expected format, try to split by file markers
		// Or just write the whole thing as the solution file
		return fmt.Errorf("could not parse fixed code format")
	}

	var solCode, testCode string
	if solIdx < testIdx {
		solCode = fixedCode[solIdx+len(solMarker) : testIdx]
		testCode = fixedCode[testIdx+len(testMarker):]
	} else {
		testCode = fixedCode[testIdx+len(testMarker) : solIdx]
		solCode = fixedCode[solIdx+len(solMarker):]
	}

	solCode = strings.TrimSpace(solCode)
	testCode = strings.TrimSpace(testCode)

	if err := os.WriteFile(filepath.Join(sessionDir, solutionFile), []byte(solCode), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(sessionDir, testFile), []byte(testCode), 0644); err != nil {
		return err
	}
	return nil
}
