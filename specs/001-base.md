# codepractice — Interview Coding Practice CLI

## Overview

A language-agnostic CLI tool that helps engineers practice coding problems under timed conditions. The CLI is written in Go but supports practice sessions in any language. An embedded AI agent generates problems, provides hints, and tracks progress.

## Core Philosophy

- **Hard time pressure**: Real interviews have time limits. This tool enforces them.
- **Tests validate completion**: AI generates problems with test cases. User writes implementation. Tests prove correctness.
- **Progressive hints, not solutions**: The AI helps without spoiling.
- **Metrics drive improvement**: Track time, rewrites, and confidence to identify patterns.

---

## Architecture

```
codepractice/
├── main.go                   # CLI entrypoint
├── cmd/
│   ├── root.go               # Root command + chat loop
│   ├── new.go                # New session command
│   ├── history.go            # Session history command
│   └── languages.go          # Language listing command
├── internal/
│   ├── agent/
│   │   ├── agent.go          # AI agent wrapper (Claude Code provider)
│   │   └── problem.go        # Problem generation, hints, tests
│   ├── session/
│   │   └── session.go        # Session state management
│   └── config/
│       └── config.go         # User configuration
├── specs/                    # Feature specifications
│   └── 001-base.md
└── go.mod
```

### Future Additions (not yet implemented)

```
├── internal/
│   ├── agent/
│   │   └── tools/            # Agent tools (timer, git, runner, etc.)
│   ├── session/
│   │   ├── watcher.go        # File change detection
│   │   └── metrics.go        # Metrics calculation
│   └── languages/
│       ├── language.go       # Language interface
│       └── ...               # Language-specific scaffolding
└── prompts/                  # Prompt template files (embedded)
```

---

## User Flow

### Starting a Session

**Interactive mode** (default):

```bash
$ codepractice new

┌─────────────────────────────────────────────────────────┐
│ New Practice Session                                    │
├─────────────────────────────────────────────────────────┤
│                                                         │
│ Pattern:     ● hashmap  ○ sliding_window  ○ two_pointers│
│              ○ bfs_dfs  ○ intervals  ○ dynamic_prog     │
│                                                         │
│ Difficulty:  ○ easy  ● medium  ○ hard                   │
│                                                         │
│ Language:    ● go  ○ python  ○ javascript  ○ rust       │
│                                                         │
│ Time Limit:  [25m_________]                             │
│                                                         │
│              [ Start Session ]                          │
└─────────────────────────────────────────────────────────┘
```

**Flags mode** (skip interactive prompts):

```bash
codepractice new --pattern=hashmap --difficulty=medium --language=go --time=25m
```

### Session Creation

1. Agent receives the request with pattern, difficulty, language, time limit
2. Agent uses `generate_problem` tool to create problem + tests
3. Agent uses `create_session` tool to scaffold:
   ```
   sessions/2024-12-12-hashmap-001/
   ├── problem.md          # Problem description
   ├── solution.go         # Stub file for user
   ├── solution_test.go    # AI-generated tests
   └── .git/               # Initialized repo
   ```
4. Agent uses `start_timer` tool
5. Agent displays problem and **stays in chat interface** (does not exit)

### Chat Interface

The chat interface remains open throughout the session. User interacts while working in their editor:

```
🎯 Generating problem...

═══════════════════════════════════════════════════════════════════
FREQUENCY COUNTER
═══════════════════════════════════════════════════════════════════

Given an array of integers, return a map where keys are the integers
and values are their frequency counts.
...

Session: sessions/2024-12-12-hashmap-001/
⏱️  Timer started: 25:00

───────────────────────────────────────────────────────────────────
[codepractice] 24:52 remaining | saves: 0

> hint
Think about what operation you'll be doing repeatedly for each
element. What data structure gives you efficient access for that
kind of operation?

[codepractice] 18:34 remaining | saves: 4

> status
Timer:    18:34 remaining
Saves:    4
Commits:  2
Rewrites: 0

[codepractice] 12:01 remaining | saves: 9

> done
Running tests...
✓ 4/4 tests passed
Session complete! Time: 12:59

Rate your confidence (1-5): 4

📊 Session saved. Nice work!

[codepractice] No active session

> (chat interface stays open, can start new session or exit)
```

### Session End States

- **done**: User completes, tests run, metrics recorded
- **giveup**: User abandons, logged as incomplete, can request solution explanation
- **timeout**: Timer expires, tests run on current state, logged with timeout flag

---

## Problem Format

Problems are defined with a hash for deduplication and optional registry submission.

````yaml
# problem.md frontmatter
---
id: hashmap-frequency-count-001
hash: sha256:a1b2c3d4...  # Hash of problem description + test signatures
pattern: hashmap
difficulty: medium
languages: [go, python, javascript, rust]
source: generated  # or "registry:issue-42"
---

# Frequency Counter

Given an array of integers, return a map where keys are the integers
and values are their frequency counts.

## Examples

Input: [1, 2, 2, 3, 3, 3]
Output: {1: 1, 2: 2, 3: 3}

Input: []
Output: {}

## Constraints

- Array length: 0 <= n <= 10^5
- Values: -10^9 <= x <= 10^9

## Function Signature

```go
func FrequencyCount(nums []int) map[int]int
```
````

### Test Generation

Tests are generated alongside the problem. The AI creates:

1. **Example cases** from the problem description
2. **Edge cases** (empty input, single element, etc.)
3. **Stress cases** (large inputs for performance)
4. **Hidden cases** (not shown to user, used for validation)

```go
// solution_test.go
package main

import (
    "reflect"
    "testing"
)

func TestFrequencyCount(t *testing.T) {
    tests := []struct {
        name     string
        input    []int
        expected map[int]int
    }{
        {"example_1", []int{1, 2, 2, 3, 3, 3}, map[int]int{1: 1, 2: 2, 3: 3}},
        {"empty", []int{}, map[int]int{}},
        {"single", []int{5}, map[int]int{5: 1}},
        {"negative", []int{-1, -1, 2}, map[int]int{-1: 2, 2: 1}},
        // Hidden cases not shown in problem.md
        {"large", generateLargeInput(), generateLargeExpected()},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := FrequencyCount(tt.input)
            if !reflect.DeepEqual(got, tt.expected) {
                t.Errorf("got %v, want %v", got, tt.expected)
            }
        })
    }
}
```

---

## Agent Prompts

### Problem Generation Prompt

```markdown
# prompts/generate_problem.md

You are generating a coding practice problem.

## Parameters
- Pattern: {{.Pattern}}
- Difficulty: {{.Difficulty}}  
- Language: {{.Language}}
- Time limit: {{.TimeLimit}}

## Pattern Definitions

### hashmap
Problems solvable with hash map/dictionary for O(1) lookups.
Common variations: frequency counting, two-sum style, grouping/bucketing.
Easy: Direct frequency count, simple lookups
Medium: Two-pass solutions, nested structures
Hard: Multiple maps, complex key construction

### sliding_window
Problems involving contiguous subarrays/substrings.
Common variations: fixed window, variable window with condition.
Easy: Fixed-size window max/min
Medium: Variable window with constraint
Hard: Multiple conditions, optimal window finding

### two_pointers
Problems using two indices moving through data.
Common variations: opposite ends, fast/slow, partitioning.
Easy: Palindrome check, sorted array operations
Medium: Three-sum, container problems  
Hard: Multiple arrays, complex conditions

[Additional patterns: bfs_dfs, intervals, dynamic_programming, sorting_searching]

## Output Format

Generate a problem matching the pattern and difficulty. Include:

1. Clear problem statement
2. 2-3 examples with input/output
3. Constraints (size limits, value ranges)
4. Function signature for the target language

Then generate test cases:
- All example cases
- 3-5 edge cases  
- 2-3 hidden cases (for validation, not shown to user)

Output as JSON:
{
  "problem": {
    "title": "...",
    "description": "...",
    "examples": [...],
    "constraints": [...],
    "signature": "..."
  },
  "tests": {
    "visible": [...],
    "hidden": [...]
  }
}
```

### Hint Prompts (Progressive)

```markdown
# prompts/hint_level_1.md

The user is working on this problem:

{{.ProblemDescription}}

They have been working for {{.ElapsedTime}} and have made {{.Saves}} saves.

Provide a LEVEL 1 hint:
- Identify the pattern category without naming the specific algorithm
- Ask a guiding question about the problem structure
- Do NOT reveal the approach or data structure to use

Example good hint: "Think about what information you need quick access to repeatedly. What kind of lookup pattern does that suggest?"

Example bad hint: "You should use a hash map here."
```

```markdown
# prompts/hint_level_2.md

[Same context as level 1]

Provide a LEVEL 2 hint:
- Name the general approach or data structure category
- Explain WHY this approach fits the problem
- Do NOT provide implementation details or pseudocode

Example good hint: "A hash-based structure would help here because you need O(1) lookups. Consider what you'd use as keys and what as values."
```

```markdown
# prompts/hint_level_3.md

[Same context as level 1]

Provide a LEVEL 3 hint:
- Provide pseudocode outline (3-5 steps)
- Explain the key insight that makes it work
- Still do NOT provide working code

Example good hint:
"Here's the approach:
1. Initialize your storage structure
2. Single pass through input, updating counts
3. Return the result

The key insight is that you only need one pass because [explanation]."
```

### Assessment Prompt

````markdown
# prompts/assess_solution.md

The user completed this problem:

{{.ProblemDescription}}

Their solution:
```{{.Language}}
{{.UserCode}}
```

Test results: {{.TestResults}}
Time taken: {{.Duration}}
Rewrites: {{.Rewrites}}

Provide brief feedback on:
1. Correctness (based on test results)
2. Time/space complexity
3. Code clarity
4. One specific suggestion for improvement

Keep feedback concise (3-5 sentences). Be encouraging but honest.
````

---

## Agent Tools

Tools are defined using Jetify AI's struct-based approach. Each tool has typed parameters and a handler function that executes automatically when the LLM calls it.

### Tool Registration

```go
import "go.jetify.com/ai"

func NewAgent(session *Session) *ai.Agent {
    return ai.NewAgent(
        ai.WithTools(
            timerTools(session)...,
            filesystemTools(session)...,
            gitTools(session)...,
            runnerTools(session)...,
            registryTools()...,
        ),
    )
}
```

### Timer Tools

```go
type StartTimerParams struct {
    Duration string `json:"duration" jsonschema:"description=Duration like 25m or 1h"`
}

type GetTimeRemainingParams struct{}

type StopTimerParams struct{}

func timerTools(s *Session) []ai.Tool {
    return []ai.Tool{
        ai.NewTool("start_timer", "Start the session countdown timer",
            func(ctx context.Context, p StartTimerParams) (string, error) {
                d, _ := time.ParseDuration(p.Duration)
                s.Timer.Start(d)
                return fmt.Sprintf("Timer started: %s", p.Duration), nil
            }),
        ai.NewTool("get_time_remaining", "Check remaining time on timer",
            func(ctx context.Context, p GetTimeRemainingParams) (string, error) {
                return s.Timer.Remaining().String(), nil
            }),
        ai.NewTool("stop_timer", "Stop timer and return elapsed time",
            func(ctx context.Context, p StopTimerParams) (string, error) {
                elapsed := s.Timer.Stop()
                return fmt.Sprintf("Elapsed: %s", elapsed), nil
            }),
    }
}
```

### Filesystem Tools

```go
type CreateSessionDirParams struct {
    Name string `json:"name" jsonschema:"description=Session directory name"`
}

type WriteFileParams struct {
    Path    string `json:"path" jsonschema:"description=File path relative to session dir"`
    Content string `json:"content" jsonschema:"description=File content to write"`
}

type ReadFileParams struct {
    Path string `json:"path" jsonschema:"description=File path to read"`
}

func filesystemTools(s *Session) []ai.Tool {
    return []ai.Tool{
        ai.NewTool("create_session_dir", "Create a new session directory",
            func(ctx context.Context, p CreateSessionDirParams) (string, error) {
                path, err := s.CreateDir(p.Name)
                if err != nil {
                    return "", err
                }
                return fmt.Sprintf("Created: %s", path), nil
            }),
        ai.NewTool("write_file", "Write content to a file",
            func(ctx context.Context, p WriteFileParams) (string, error) {
                return "File written", s.WriteFile(p.Path, p.Content)
            }),
        ai.NewTool("read_file", "Read content from a file",
            func(ctx context.Context, p ReadFileParams) (string, error) {
                return s.ReadFile(p.Path)
            }),
    }
}
```

### Git Tools

```go
type InitRepoParams struct{}

type CommitParams struct {
    Message string `json:"message" jsonschema:"description=Commit message"`
}

type GetDiffStatsParams struct{}

func gitTools(s *Session) []ai.Tool {
    return []ai.Tool{
        ai.NewTool("git_init", "Initialize git repository in session dir",
            func(ctx context.Context, p InitRepoParams) (string, error) {
                return "Repository initialized", s.Git.Init()
            }),
        ai.NewTool("git_commit", "Commit current changes",
            func(ctx context.Context, p CommitParams) (string, error) {
                return "Committed", s.Git.Commit(p.Message)
            }),
        ai.NewTool("git_diff_stats", "Get additions/deletions since last commit",
            func(ctx context.Context, p GetDiffStatsParams) (string, error) {
                add, del, _ := s.Git.DiffStats()
                return fmt.Sprintf("+%d -%d", add, del), nil
            }),
    }
}
```

### Test Runner Tools

```go
type RunTestsParams struct {
    Language string `json:"language" jsonschema:"description=Language to run tests for"`
}

type TestResult struct {
    Passed   int           `json:"passed"`
    Failed   int           `json:"failed"`
    Total    int           `json:"total"`
    Failures []TestFailure `json:"failures,omitempty"`
    Duration time.Duration `json:"duration"`
}

func runnerTools(s *Session) []ai.Tool {
    return []ai.Tool{
        ai.NewTool("run_tests", "Run tests for the current solution",
            func(ctx context.Context, p RunTestsParams) (TestResult, error) {
                lang, _ := GetLanguage(p.Language)
                return s.Runner.Run(lang)
            }),
    }
}
```

### Registry Tools

```go
type FetchProblemParams struct {
    Hash string `json:"hash" jsonschema:"description=Problem hash to fetch"`
}

type ListProblemsParams struct {
    Pattern    string `json:"pattern,omitempty" jsonschema:"description=Filter by pattern"`
    Difficulty string `json:"difficulty,omitempty" jsonschema:"description=Filter by difficulty"`
}

func registryTools() []ai.Tool {
    return []ai.Tool{
        ai.NewTool("fetch_problem", "Fetch a problem from the registry by hash",
            func(ctx context.Context, p FetchProblemParams) (*Problem, error) {
                return registry.Fetch(p.Hash)
            }),
        ai.NewTool("list_problems", "List problems from registry with optional filters",
            func(ctx context.Context, p ListProblemsParams) ([]ProblemSummary, error) {
                return registry.List(p.Pattern, p.Difficulty)
            }),
    }
}
```

---

## Session Storage

### User Config Directory

```
~/.codepractice/
├── config.yaml           # User configuration
├── sessions.json         # Session history and metrics
└── languages/            # Plugin language definitions
    ├── kotlin.md
    ├── swift.md
    └── ...
```

### Config File

```yaml
# ~/.codepractice/config.yaml
api:
  provider: anthropic  # anthropic, openai, ollama, google, etc.
  key: ${LLM_API_KEY}  # Can reference env var
  model: claude-sonnet-4-20250514  # Provider-specific model name

defaults:
  language: go
  time_limit: 25m
  difficulty: medium

registry:
  enabled: true
  repo: codepractice/problem-registry  # GitHub repo for issues
  
metrics:
  auto_commit: true
  commit_interval: 60s  # Auto-commit every 60s during session
  prompt_rewrites: true  # Ask user to confirm rewrites
```

### Session Record

```json
// ~/.codepractice/sessions.json
{
  "sessions": [
    {
      "id": "2024-12-12-hashmap-001",
      "problem_hash": "sha256:a1b2c3d4...",
      "pattern": "hashmap",
      "difficulty": "medium",
      "language": "go",
      "time_limit_seconds": 1500,
      "started_at": "2024-12-12T10:00:00Z",
      "completed_at": "2024-12-12T10:14:38Z",
      "duration_seconds": 878,
      "status": "completed",
      "tests": {
        "passed": 4,
        "failed": 0,
        "total": 4
      },
      "metrics": {
        "saves": 14,
        "rewrites": 1,
        "commits": 8,
        "hints_used": 1,
        "hint_max_level": 1
      },
      "confidence": 4,
      "notes": ""
    }
  ]
}
```

---

## Language Support

Each language implements this interface:

```go
type Language interface {
    Name() string
    Extensions() []string
    
    // Scaffolding
    SolutionTemplate(signature string) string
    TestTemplate(tests []TestCase) string
    
    // Execution  
    TestCommand(dir string) *exec.Cmd
    ParseTestOutput(output string) TestResult
}
```

### Example: Go Implementation

```go
type GoLang struct{}

func (g GoLang) Name() string { return "go" }
func (g GoLang) Extensions() []string { return []string{".go"} }

func (g GoLang) SolutionTemplate(signature string) string {
    return fmt.Sprintf(`package main

// Implement your solution here
%s {
    // TODO: implement
    panic("not implemented")
}
`, signature)
}

func (g GoLang) TestCommand(dir string) *exec.Cmd {
    return exec.Command("go", "test", "-v", "./...")
}
```

### Plugin Languages

For languages beyond the core four (Go, Python, JavaScript, Rust), users can add plugin definitions via markdown files in `~/.codepractice/languages/`.

#### Plugin File Format

````markdown
---
name: kotlin
extensions: [.kt]
test_command: gradle test          # Optional - agent infers if omitted
test_output_format: junit          # Optional hint for parsing
---

# Kotlin Language Support

## Solution Template

Generate a Kotlin file with:
- Package declaration matching the session directory name
- A function stub matching the signature from the problem
- Use idiomatic Kotlin (prefer `when` over `if-else chains`, etc.)

## Test Template

Generate tests using kotlin.test:
- Use `@Test` annotation
- Use `assertEquals`, `assertTrue` for assertions
- Group related tests in a test class

## Example Solution Stub

```kotlin
package session

fun frequencyCount(nums: List<Int>): Map<Int, Int> {
    TODO("Implement your solution")
}
```

## Example Test File

```kotlin
package session

import kotlin.test.Test
import kotlin.test.assertEquals

class SolutionTest {
    @Test
    fun testExample1() {
        assertEquals(mapOf(1 to 1, 2 to 2), frequencyCount(listOf(1, 2, 2)))
    }
}
```
````

#### Language Resolution

The system checks hardcoded languages first, then falls back to plugins:

```go
func GetLanguage(name string) (Language, error) {
    // Check hardcoded languages first (fast, no API call)
    switch name {
    case "go":
        return GoLang{}, nil
    case "python":
        return PythonLang{}, nil
    case "javascript", "js":
        return JavaScriptLang{}, nil
    case "rust":
        return RustLang{}, nil
    }

    // Check for plugin language (requires API call for scaffolding)
    pluginPath := filepath.Join(configDir, "languages", name+".md")
    if _, err := os.Stat(pluginPath); err == nil {
        return PluginLang{Path: pluginPath}, nil
    }

    return nil, fmt.Errorf("unsupported language: %s", name)
}
```

#### PluginLang Implementation

```go
type PluginLang struct {
    Path string
    // Parsed from frontmatter
    name        string
    extensions  []string
    testCommand string // Optional
}

func (p PluginLang) SolutionTemplate(signature string) string {
    // Agent generates using the markdown prompt + signature
    return agent.GenerateFromPrompt(p.Path, "solution", signature)
}

func (p PluginLang) TestCommand(dir string) *exec.Cmd {
    if p.testCommand != "" {
        return parseCommand(p.testCommand, dir)
    }
    // Agent infers appropriate test command
    return agent.InferTestCommand(p.name, dir)
}
```

---

## CLI Commands

```bash
# Resume or start chat interface
codepractice                      # Opens chat interface in current session
                                  # If no active session, prompts to start one

# Start new session (interactive by default)
codepractice new                  # Interactive form prompts for options
codepractice new [flags]          # Flags override interactive prompts
  --pattern     Problem pattern (hashmap, sliding_window, etc.)
  --difficulty  easy|medium|hard
  --language    Target language (go, python, js, rust)
  --time        Time limit (default: 25m)
  --problem     Use specific problem by hash
  --dir         Session directory (default: ./sessions/<timestamp>-<pattern>/)

# Chat interface commands (during session)
hint           Get progressive hint
status         Show timer, saves, metrics
rewrite        Mark current state as a rewrite
done           End session, run tests
giveup         Abandon session

# Outside session
codepractice history              # Show all sessions
codepractice history --pattern=X  # Filter by pattern
codepractice stats                # Aggregate statistics
codepractice registry search      # Browse problem registry
codepractice registry submit      # Submit current problem

# Language management
codepractice languages            # List available languages (core + plugins)
codepractice languages --add      # Interactive helper to create plugin
```

### Directory Behavior

- **No active session**: `codepractice` in an empty dir offers to start a new session
- **Active session**: `codepractice` resumes the chat interface for the current session
- **Session conflict**: `codepractice new` in an existing session dir shows an error:
  ```
  Error: This directory already contains a session.
  Use --dir to specify a different location, or run `codepractice` to resume.
  ```

---

## File Watching & Rewrite Detection

The watcher monitors the session directory for changes:

```go
type Watcher struct {
    saves        int
    lastContent  string
    lastSaveTime time.Time
}

func (w *Watcher) OnChange(path string) {
    content := readFile(path)
    w.saves++
    
    // Calculate similarity to detect potential rewrites
    similarity := calculateSimilarity(w.lastContent, content)
    
    // If major change (< 50% similar) and config.prompt_rewrites
    if similarity < 0.5 && config.PromptRewrites {
        // Agent asks: "That was a significant change. Mark as rewrite? (y/n)"
    }
    
    w.lastContent = content
    w.lastSaveTime = time.Now()
    
    // Auto-commit if enabled
    if config.AutoCommit && time.Since(lastCommit) > config.CommitInterval {
        git.Commit(fmt.Sprintf("auto: save %d", w.saves))
    }
}
```

---

## GitHub Registry Integration

Problems can be submitted to a shared registry via GitHub Issues:

### Issue Format

```markdown
Title: [hashmap][medium] Frequency Counter

Labels: pattern:hashmap, difficulty:medium, languages:go,python,js

Body:
---
hash: sha256:a1b2c3d4e5f6...
---

[Full problem.md content]

---
## Test Signatures (for validation)
- `test_example_1`
- `test_empty`
- `test_single`
- `test_negative`
```

### Reactions as Ratings

- 👍 = Good problem, appropriate difficulty
- 👎 = Problem is flawed or unclear  
- 🎉 = Great problem, highly recommended
- 😕 = Difficulty mislabeled

---

## Implementation Phases

### Phase 1: Core Loop
- [ ] CLI skeleton with `new` command
- [ ] Basic agent with problem generation
- [ ] Session directory scaffolding
- [ ] Timer implementation
- [ ] Companion mode with `hint`, `status`, `done`

### Phase 2: Metrics & Tracking
- [ ] File watcher with save counting
- [ ] Git integration for commits
- [ ] Rewrite detection
- [ ] Session storage (JSON)
- [ ] `history` command

### Phase 3: Multi-Language
- [ ] Language interface
- [ ] Go, Python, JavaScript, Rust implementations
- [ ] Test runner abstraction

### Phase 4: Registry
- [ ] Problem hashing
- [ ] GitHub issue creation
- [ ] Problem fetching
- [ ] Rating aggregation

---

## Dependencies

```go
// go.mod
module github.com/user/codepractice

require (
    github.com/spf13/cobra v1.8.0          // CLI framework
    github.com/charmbracelet/huh v0.6.0    // Interactive forms
    github.com/fsnotify/fsnotify v1.7.0    // File watching
    go.jetify.com/ai v0.1.0                // LLM integration (OpenAI, Anthropic, Ollama)
    github.com/google/go-github/v57        // GitHub API
    gopkg.in/yaml.v3 v3.0.1                // Config parsing
)
```

---

## Example Session Transcript

```
$ codepractice new --pattern=hashmap --difficulty=medium --language=go

🎯 Generating problem...

═══════════════════════════════════════════════════════════════════
FREQUENCY COUNTER
═══════════════════════════════════════════════════════════════════

Given an array of integers, return a map where keys are the integers
and values are their frequency counts.

Examples:
  Input:  [1, 2, 2, 3, 3, 3]
  Output: {1: 1, 2: 2, 3: 3}

  Input:  []
  Output: {}

Constraints:
  - 0 <= len(nums) <= 10^5
  - -10^9 <= nums[i] <= 10^9

═══════════════════════════════════════════════════════════════════

Session: sessions/2024-12-12-hashmap-001/
Files created:
  - problem.md
  - solution.go
  - solution_test.go

⏱️  Timer started: 25:00

[codepractice] 24:52 remaining | saves: 0

> hint

Think about what operation you'll be doing repeatedly for each 
element. What data structure gives you efficient access for that 
kind of operation?

[codepractice] 18:34 remaining | saves: 4

> status

Timer:    18:34 remaining
Saves:    4
Commits:  2
Rewrites: 0

[codepractice] 12:01 remaining | saves: 9

> done

Running tests...

=== RUN   TestFrequencyCount/example_1
--- PASS: TestFrequencyCount/example_1 (0.00s)
=== RUN   TestFrequencyCount/empty
--- PASS: TestFrequencyCount/empty (0.00s)
=== RUN   TestFrequencyCount/single
--- PASS: TestFrequencyCount/single (0.00s)
=== RUN   TestFrequencyCount/negative
--- PASS: TestFrequencyCount/negative (0.00s)

✓ 4/4 tests passed

Session complete!
  Time:     12:59 (of 25:00)
  Saves:    9
  Rewrites: 0
  Hints:    1 (level 1)

Rate your confidence (1-5): 4

📊 Session saved. Nice work!
```