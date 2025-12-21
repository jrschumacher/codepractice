package session

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jrschumacher/codepractice/internal/languages"
	_ "github.com/jrschumacher/codepractice/internal/languages/drivers" // Register drivers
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
	// Get language driver
	driver := languages.Get(s.Language)
	if driver == nil {
		return fmt.Errorf("unsupported language: %s", s.Language)
	}

	// Create session directory
	if err := os.MkdirAll(s.Dir, 0755); err != nil {
		return err
	}

	// Save session metadata
	if err := s.Save(); err != nil {
		return err
	}

	// Create placeholder files
	ext := driver.Extension()

	placeholders := map[string]string{
		"problem.md":          fmt.Sprintf("# Problem\n\nProblem will be generated here.\n\nPattern: %s\nDifficulty: %s\n", s.Pattern, s.Difficulty),
		"solution" + ext:      driver.SolutionStub(),
		"solution_test" + ext: driver.TestStub(),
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

