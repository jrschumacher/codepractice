package drivers

import "github.com/jrschumacher/codepractice/internal/languages"

func init() {
	languages.Register(&RustDriver{})
}

// RustDriver implements the Driver interface for Rust
type RustDriver struct{}

func (d *RustDriver) Name() string {
	return "rust"
}

func (d *RustDriver) Extension() string {
	return ".rs"
}

func (d *RustDriver) SolutionStub() string {
	return `pub fn solution() {
    // Implement your solution here
    todo!()
}
`
}

func (d *RustDriver) TestStub() string {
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
}

func (d *RustDriver) TestCommand() string {
	return "cargo test"
}

func (d *RustDriver) BuildCommand() string {
	return "cargo build"
}
