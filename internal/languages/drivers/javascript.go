package drivers

import "github.com/jrschumacher/codepractice/internal/languages"

func init() {
	languages.Register(&JavaScriptDriver{})
}

// JavaScriptDriver implements the Driver interface for JavaScript
type JavaScriptDriver struct{}

func (d *JavaScriptDriver) Name() string {
	return "javascript"
}

func (d *JavaScriptDriver) Extension() string {
	return ".js"
}

func (d *JavaScriptDriver) SolutionStub() string {
	return `function solution() {
  // Implement your solution here
  throw new Error("not implemented");
}

module.exports = { solution };
`
}

func (d *JavaScriptDriver) TestStub() string {
	return `const { solution } = require("./solution");

describe("Solution", () => {
  test.skip("no tests generated yet", () => {
    // Tests will be generated here
  });
});
`
}

func (d *JavaScriptDriver) TestCommand() string {
	return "npm test"
}

func (d *JavaScriptDriver) BuildCommand() string {
	return "node --check solution.js"
}
