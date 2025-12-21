package languages

// Driver defines the interface for language-specific behavior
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

	// BuildCommand returns the command to check compilation (e.g., "go build")
	BuildCommand() string
}
