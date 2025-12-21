package agent

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// Problem represents a generated coding problem
type Problem struct {
	Title       string
	Description string
	Examples    []Example
	Constraints []string
	Signature   string
	Tests       []TestCase
}

// Example is an input/output example for a problem
type Example struct {
	Input  string
	Output string
}

// TestCase is a test case for validating solutions
type TestCase struct {
	Name     string
	Input    string
	Expected string
	Hidden   bool
}

// GenerateProblem generates a new coding problem based on pattern, difficulty, and language
func (a *Agent) GenerateProblem(ctx context.Context, pattern, difficulty, language string) (*Problem, string, error) {
	systemPrompt := `You are a coding interview problem generator. Generate problems that are:
- Clear and unambiguous
- Appropriately difficult for the specified level
- Solvable within a timed practice session (25-45 minutes)

Output the problem in a clean markdown format.

CRITICAL: Do NOT include any hints, solutions, approaches, or suggestions about how to solve the problem. The user will discover the approach themselves. Do NOT mention the algorithm pattern or data structure to use.`

	userPrompt := fmt.Sprintf(`Generate a %s difficulty coding problem that can be optimally solved using the %s pattern, for %s.

Include ONLY:
1. A clear problem title
2. Problem description with context (like a real interview question)
3. 2-3 examples with input and output
4. Constraints (size limits, value ranges)
5. Function signature for %s

Do NOT include:
- Hints or solution approaches
- References to the pattern or algorithm
- Any guidance on how to solve it

The problem should read like a real interview question with no clues about the solution.`, difficulty, pattern, language, language)

	response, err := a.ChatWithSystem(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate problem: %w", err)
	}

	// For now, return the raw markdown - we can parse it later
	return nil, response, nil
}

// GenerateTests generates test cases for a problem
func (a *Agent) GenerateTests(ctx context.Context, problemDescription, language string) (string, error) {
	systemPrompt := fmt.Sprintf(`You are a test case generator for %s. Generate comprehensive test cases including:
- Example cases from the problem
- Edge cases (empty input, single element, etc.)
- Boundary cases
- A few hidden/stress test cases

Output valid %s test code that can be saved directly to a test file.

IMPORTANT: Output ONLY raw code. Do NOT wrap in markdown code fences.`, language, language)

	userPrompt := fmt.Sprintf(`Generate test cases for this problem:

%s

Output only the test code, no explanations, no markdown.`, problemDescription)

	response, err := a.ChatWithSystem(ctx, systemPrompt, userPrompt)
	if err != nil {
		return "", err
	}
	return stripMarkdownFences(response), nil
}

// GenerateSolutionStub generates a solution stub for a problem
func (a *Agent) GenerateSolutionStub(ctx context.Context, problemDescription, language string) (string, error) {
	systemPrompt := fmt.Sprintf(`You are a code generator for %s. Generate only a function stub with:
- Correct function signature
- TODO comment for implementation
- Panic or raise NotImplementedError

IMPORTANT: Output ONLY raw code. Do NOT wrap in markdown code fences.`, language)

	userPrompt := fmt.Sprintf(`Generate a solution stub for this problem:

%s

Output only the code, no markdown.`, problemDescription)

	response, err := a.ChatWithSystem(ctx, systemPrompt, userPrompt)
	if err != nil {
		return "", err
	}
	return stripMarkdownFences(response), nil
}

// GetHint provides a progressive hint for a problem
func (a *Agent) GetHint(ctx context.Context, problemDescription string, hintLevel int, elapsedTime string) (string, error) {
	var systemPrompt string

	switch hintLevel {
	case 1:
		systemPrompt = `You are a coding mentor. Provide a LEVEL 1 hint:
- Identify the pattern category without naming the specific algorithm
- Ask a guiding question about the problem structure
- Do NOT reveal the approach or data structure to use

Be encouraging but don't give away the solution.`
	case 2:
		systemPrompt = `You are a coding mentor. Provide a LEVEL 2 hint:
- Name the general approach or data structure category
- Explain WHY this approach fits the problem
- Do NOT provide implementation details or pseudocode`
	case 3:
		systemPrompt = `You are a coding mentor. Provide a LEVEL 3 hint:
- Provide a pseudocode outline (3-5 steps)
- Explain the key insight that makes it work
- Still do NOT provide working code`
	default:
		systemPrompt = `You are a coding mentor providing hints. Be helpful but don't give away the solution.`
	}

	userPrompt := fmt.Sprintf(`The user is working on this problem (elapsed time: %s):

%s

Provide an appropriate hint.`, elapsedTime, problemDescription)

	return a.ChatWithSystem(ctx, systemPrompt, userPrompt)
}

// stripMarkdownFences removes markdown code fences from a string
// Handles both ```lang and ``` formats
func stripMarkdownFences(s string) string {
	s = strings.TrimSpace(s)

	// Pattern to match opening fence with optional language identifier
	openFence := regexp.MustCompile("^```[a-zA-Z]*\\s*\n?")
	// Pattern to match closing fence
	closeFence := regexp.MustCompile("\n?```\\s*$")

	s = openFence.ReplaceAllString(s, "")
	s = closeFence.ReplaceAllString(s, "")

	return strings.TrimSpace(s)
}
