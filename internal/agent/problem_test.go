package agent

import "testing"

func TestStripMarkdownFences(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "with go fence",
			input:    "```go\npackage main\n\nfunc main() {}\n```",
			expected: "package main\n\nfunc main() {}",
		},
		{
			name:     "with plain fence",
			input:    "```\nsome code\n```",
			expected: "some code",
		},
		{
			name:     "no fence",
			input:    "package main\n\nfunc main() {}",
			expected: "package main\n\nfunc main() {}",
		},
		{
			name:     "with python fence",
			input:    "```python\ndef hello():\n    pass\n```",
			expected: "def hello():\n    pass",
		},
		{
			name:     "with whitespace",
			input:    "  ```go\ncode\n```  ",
			expected: "code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripMarkdownFences(tt.input)
			if got != tt.expected {
				t.Errorf("stripMarkdownFences() = %q, want %q", got, tt.expected)
			}
		})
	}
}
