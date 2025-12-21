package drivers

import "github.com/jrschumacher/codepractice/internal/languages"

func init() {
	languages.Register(&GoDriver{})
}

// GoDriver implements the Driver interface for Go
type GoDriver struct{}

func (d *GoDriver) Name() string {
	return "go"
}

func (d *GoDriver) Extension() string {
	return ".go"
}

func (d *GoDriver) SolutionStub() string {
	return `package main

// Implement your solution here
func Solution() {
	panic("not implemented")
}
`
}

func (d *GoDriver) TestStub() string {
	return `package main

import "testing"

func TestSolution(t *testing.T) {
	// Tests will be generated here
	t.Skip("No tests generated yet")
}
`
}

func (d *GoDriver) TestCommand() string {
	return "go test ./..."
}

func (d *GoDriver) BuildCommand() string {
	return "go build"
}
