package drivers

import "github.com/jrschumacher/codepractice/internal/languages"

func init() {
	languages.Register(&PythonDriver{})
}

// PythonDriver implements the Driver interface for Python
type PythonDriver struct{}

func (d *PythonDriver) Name() string {
	return "python"
}

func (d *PythonDriver) Extension() string {
	return ".py"
}

func (d *PythonDriver) SolutionStub() string {
	return `def solution():
    """Implement your solution here"""
    raise NotImplementedError()
`
}

func (d *PythonDriver) TestStub() string {
	return `import unittest

class TestSolution(unittest.TestCase):
    def test_solution(self):
        # Tests will be generated here
        self.skipTest("No tests generated yet")

if __name__ == "__main__":
    unittest.main()
`
}

func (d *PythonDriver) TestCommand() string {
	return "python -m pytest"
}

func (d *PythonDriver) BuildCommand() string {
	return "python -m py_compile solution.py"
}
