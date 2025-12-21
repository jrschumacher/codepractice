package session

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Session struct {
	ID         string    `yaml:"id"`
	Pattern    string    `yaml:"pattern"`
	Difficulty string    `yaml:"difficulty"`
	Language   string    `yaml:"language"`
	TimeLimit  string    `yaml:"time_limit"`
	Dir        string    `yaml:"dir"`
	CreatedAt  time.Time `yaml:"created_at"`
}

const metadataFile = ".codepractice.yaml"

// New creates a new session with the given parameters
func New(pattern, difficulty, language, timeLimit string) (*Session, error) {
	timestamp := time.Now().Format("2006-01-02")
	id := fmt.Sprintf("%s-%s-%03d", timestamp, pattern, generateSequence(pattern))

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	sessionDir := filepath.Join(cwd, "sessions", id)

	s := &Session{
		ID:         id,
		Pattern:    pattern,
		Difficulty: difficulty,
		Language:   language,
		TimeLimit:  timeLimit,
		Dir:        sessionDir,
		CreatedAt:  time.Now(),
	}

	if err := s.Create(); err != nil {
		return nil, err
	}

	return s, nil
}

// Create creates the session directory and placeholder files
func (s *Session) Create() error {
	// Create session directory
	if err := os.MkdirAll(s.Dir, 0755); err != nil {
		return err
	}

	// Save session metadata
	if err := s.Save(); err != nil {
		return err
	}

	// Create placeholder files
	ext := languageExtension(s.Language)

	placeholders := map[string]string{
		"problem.md": fmt.Sprintf("# Problem\n\nProblem will be generated here.\n\nPattern: %s\nDifficulty: %s\n", s.Pattern, s.Difficulty),
		"solution" + ext: solutionStub(s.Language),
		"solution_test" + ext: testStub(s.Language),
	}

	for name, content := range placeholders {
		path := filepath.Join(s.Dir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

// Save writes session metadata to .codepractice.yaml
func (s *Session) Save() error {
	path := filepath.Join(s.Dir, metadataFile)
	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load attempts to load a session from the current directory
func Load() (*Session, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	return LoadFrom(cwd)
}

// LoadFrom attempts to load a session from the given directory
func LoadFrom(dir string) (*Session, error) {
	path := filepath.Join(dir, metadataFile)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var s Session
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}

	return &s, nil
}

// Exists checks if a session exists in the current directory
func Exists() bool {
	cwd, err := os.Getwd()
	if err != nil {
		return false
	}

	path := filepath.Join(cwd, metadataFile)
	_, err = os.Stat(path)
	return err == nil
}

// ExistsIn checks if a session exists in the given directory
func ExistsIn(dir string) bool {
	path := filepath.Join(dir, metadataFile)
	_, err := os.Stat(path)
	return err == nil
}

func generateSequence(pattern string) int {
	// TODO: Scan sessions directory to find next sequence number
	return 1
}

func languageExtension(lang string) string {
	switch lang {
	case "go":
		return ".go"
	case "python":
		return ".py"
	case "javascript":
		return ".js"
	case "rust":
		return ".rs"
	default:
		return ".txt"
	}
}

func solutionStub(lang string) string {
	switch lang {
	case "go":
		return `package main

// Implement your solution here
func Solution() {
	panic("not implemented")
}
`
	case "python":
		return `def solution():
    """Implement your solution here"""
    raise NotImplementedError()
`
	case "javascript":
		return `function solution() {
  // Implement your solution here
  throw new Error("not implemented");
}

module.exports = { solution };
`
	case "rust":
		return `pub fn solution() {
    // Implement your solution here
    todo!()
}
`
	default:
		return "// Implement your solution here\n"
	}
}

func testStub(lang string) string {
	switch lang {
	case "go":
		return `package main

import "testing"

func TestSolution(t *testing.T) {
	// Tests will be generated here
	t.Skip("No tests generated yet")
}
`
	case "python":
		return `import unittest

class TestSolution(unittest.TestCase):
    def test_solution(self):
        # Tests will be generated here
        self.skipTest("No tests generated yet")

if __name__ == "__main__":
    unittest.main()
`
	case "javascript":
		return `const { solution } = require("./solution");

describe("Solution", () => {
  test.skip("no tests generated yet", () => {
    // Tests will be generated here
  });
});
`
	case "rust":
		return `#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore]
    fn test_solution() {
        // Tests will be generated here
    }
}
`
	default:
		return "// Tests will be generated here\n"
	}
}
