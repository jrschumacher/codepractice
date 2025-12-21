# Spec 002: Language Driver System

## Overview

Refactor language-specific code from embedded switch statements into a modular driver architecture. This enables:
- Easy addition of new languages
- User-defined languages via markdown files
- Consistent interface for language operations

## Current State

Language-specific logic is embedded in `internal/session/session.go` via three switch statements:
- `languageExtension()` - returns file extension
- `solutionStub()` - returns placeholder solution code
- `testStub()` - returns placeholder test code

## Proposed Architecture

```
internal/
├── languages/
│   ├── driver.go           # Driver interface definition
│   ├── registry.go         # Driver lookup and registration
│   └── drivers/
│       ├── go.go           # Go language driver
│       ├── python.go       # Python language driver
│       ├── javascript.go   # JavaScript language driver
│       └── rust.go         # Rust language driver
```

## Driver Interface

```go
type Driver interface {
    // Name returns the language identifier (e.g., "go", "python")
    Name() string

    // Extension returns the file extension including the dot (e.g., ".go", ".py")
    Extension() string

    // SolutionStub returns a placeholder solution file content
    SolutionStub() string

    // TestStub returns a placeholder test file content
    TestStub() string

    // TestCommand returns the command to run tests (e.g., "go test ./...")
    TestCommand() string
}
```

## Registry

The registry provides driver lookup by name:

```go
// Get returns a driver by name, or nil if not found
func Get(name string) Driver

// Register adds a driver to the registry
func Register(driver Driver)

// All returns all registered drivers
func All() []Driver

// Names returns all registered driver names
func Names() []string
```

## Built-in Drivers

### Go
- Extension: `.go`
- Test command: `go test ./...`

### Python
- Extension: `.py`
- Test command: `python -m pytest` or `python -m unittest`

### JavaScript
- Extension: `.js`
- Test command: `npm test` or `npx jest`

### Rust
- Extension: `.rs`
- Test command: `cargo test`

## Future: User-Defined Languages

Users can define custom languages via markdown files in `~/.codepractice/languages/`:

```
~/.codepractice/languages/
├── typescript.md
├── ruby.md
└── elixir.md
```

### Markdown Format

```markdown
# TypeScript

## Extension
.ts

## Solution Stub
```typescript
function solution(): void {
  // Implement your solution here
  throw new Error("not implemented");
}

export { solution };
```

## Test Stub
```typescript
import { solution } from "./solution";

describe("Solution", () => {
  test.skip("no tests generated yet", () => {
    // Tests will be generated here
  });
});
```

## Test Command
npx jest
```

The markdown parser extracts:
- Language name from H1
- Extension from "## Extension" section
- Solution stub from "## Solution Stub" code block
- Test stub from "## Test Stub" code block
- Test command from "## Test Command" section

## Integration Points

### Session Package
Update `internal/session/session.go` to use the languages package:

```go
import "github.com/jrschumacher/codepractice/internal/languages"

func (s *Session) Create() error {
    driver := languages.Get(s.Language)
    if driver == nil {
        return fmt.Errorf("unsupported language: %s", s.Language)
    }

    ext := driver.Extension()
    // ... use driver.SolutionStub(), driver.TestStub()
}
```

### Languages Command
Update `cmd/languages.go` to list drivers dynamically:

```go
for _, name := range languages.Names() {
    driver := languages.Get(name)
    fmt.Printf("  %s (%s)\n", name, driver.Extension())
}
```

### New Command
Validate language selection against registered drivers.

## Implementation Steps

1. Create `internal/languages/registry.go` with registration and lookup
2. Create driver implementations in `internal/languages/drivers/`
3. Update `internal/session/session.go` to use drivers
4. Update `cmd/languages.go` to use registry
5. Add validation in `cmd/new.go`
6. (Future) Add markdown driver loader for user-defined languages

## Success Criteria

- [ ] All four built-in languages work as before
- [ ] `codepractice languages` lists drivers from registry
- [ ] Session creation uses driver interface
- [ ] Adding a new language requires only one new file
- [ ] Tests pass for all drivers
