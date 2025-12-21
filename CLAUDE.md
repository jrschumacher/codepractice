# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

codepractice is a Go CLI tool for timed coding interview practice. An embedded AI agent generates problems, provides progressive hints, and tracks metrics. The CLI supports multiple languages for practice sessions.

## Build & Test Commands

```bash
# Build
go build -o codepractice ./cmd/codepractice

# Run tests
go test ./...

# Run single test
go test -v -run TestName ./path/to/package

# Run with race detection
go test -race ./...
```

## Architecture

### Core Components

- **cmd/codepractice/main.go** - CLI entrypoint using Cobra
- **internal/agent/** - AI agent orchestration with prompt templates and tools
- **internal/session/** - Session state, file watching, metrics calculation
- **internal/config/** - User configuration (~/.codepractice/config.yaml)
- **internal/languages/** - Language-specific scaffolding and test runners

### Agent Tools (internal/agent/tools/)

The agent interacts with the system through discrete tools:
- **timer.go** - Session countdown management
- **filesystem.go** - Session directory and file creation
- **git.go** - Auto-commit tracking and diff analysis
- **runner.go** - Language-specific test execution
- **registry.go** - GitHub issue integration for problem sharing

### Language Support

**Core languages** (Go, Python, JavaScript, Rust) have hardcoded implementations for fast, deterministic scaffolding with no API call required.

**Plugin languages** can be added via markdown prompt files in `~/.codepractice/languages/`. The agent generates scaffolding from these prompts at session start.

Language interface:
```go
type Language interface {
    Name() string
    Extensions() []string
    SolutionTemplate(signature string) string
    TestTemplate(tests []TestCase) string
    TestCommand(dir string) *exec.Cmd
    ParseTestOutput(output string) TestResult
}
```

### Session Flow

1. `codepractice new` → Agent generates problem + tests → Creates session directory
2. Companion mode: User works in editor, interacts via stdin (hint/status/done)
3. File watcher tracks saves, detects rewrites, auto-commits
4. On completion: tests run, metrics recorded to ~/.codepractice/sessions.json

### Key Dependencies

- github.com/spf13/cobra - CLI framework
- github.com/fsnotify/fsnotify - File watching
- github.com/anthropics/anthropic-sdk-go - AI integration
- github.com/google/go-github/v57 - Registry integration
