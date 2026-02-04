package tests

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilberton/vort/pkg/checker"
	"github.com/wilberton/vort/pkg/emitter"
	"github.com/wilberton/vort/pkg/lexer"
	"github.com/wilberton/vort/pkg/parser"
)

type ExpectedError struct {
	Line    int
	Message string
}

type TestResult struct {
	Path        string
	Passed      bool
	FailureType string // "parsing", "type checking", or "runtime"
}

func TestCompiler(t *testing.T) {
	// Walk through the tests directory
	// Tests are assumed to be in the "tests" root directory, where this file resides, or subdirs.
	// Since we are running `go test ./tests/...`, `.` is the tests dir.
	
	// Actually, if we run `go test ./tests/...`, the CWD is that package directory usually.
	// But let's be safe and search recursively.
	
	var results []TestResult
	
	fmt.Println("\n--- Running Compiler Tests ---")

	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".ts") {
			return nil
		}
		if strings.Contains(path, "node_modules") {
			return nil // JIC
		}

		result := runTestFile(t, path)
		results = append(results, result)
		return nil
	})

	if err != nil {
		t.Fatalf("Error walking tests directory: %v", err)
	}

	// Count passed and failed tests
	var passedCount, failedCount int
	var failedTests []TestResult
	for _, result := range results {
		if result.Passed {
			passedCount++
		} else {
			failedCount++
			failedTests = append(failedTests, result)
		}
	}

	fmt.Printf("\n--- Test Summary ---\n")
	fmt.Printf("Total: %d tests\n", len(results))
	fmt.Printf("Passed: %d\n", passedCount)
	fmt.Printf("Failed: %d\n", failedCount)
	
	if failedCount > 0 {
		fmt.Printf("\nFailed Tests:\n")
		for _, result := range failedTests {
			fmt.Printf("  - %s (failed at: %s)\n", result.Path, result.FailureType)
		}
		fmt.Printf("\n")
		t.Errorf("Some tests failed")
	}
}

func runTestFile(t *testing.T, path string) TestResult {
	content, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("Failed to read file %s: %v", path, err)
		return TestResult{Path: path, Passed: false, FailureType: "file read"}
	}
	source := string(content)

	// Print test file name
	fmt.Printf("\n[%s]\n", path)
	
	// 1. Parse expected errors from comments
	expectedErrors := parseExpectedErrors(source)
	isErrorTest := len(expectedErrors) > 0

	// 2. Run compiler pipeline - PARSING PHASE
	l := lexer.New(source)
	p := parser.New(l, path)
	program := p.ParseProgram()
	
	// Map actual errors by line
	actualByLine := make(map[int][]string)
	
	// Collect parser errors
	for _, pe := range p.Errors {
		line := parseLineFromParserError(pe)
		actualByLine[line] = append(actualByLine[line], pe)
	}

	parseSuccess := len(p.Errors) == 0
	
	// 3. TYPE CHECKING PHASE (only if no parser errors, or if we want to catch all)
	// For now, if there are parser errors, we usually can't reliably type check.
	// But let's check what the user wants. In many cases, parser errors mean we stop.
	if parseSuccess {
		fmt.Printf("  ✓ Parsing: PASS\n")
		c := checker.New()
		c.Check(program)
		for _, ce := range c.Errors {
			actualByLine[ce.Line] = append(actualByLine[ce.Line], ce.Msg)
		}
	} else {
		fmt.Printf("  ✗ Parsing: %d error(s) found\n", len(p.Errors))
	}

	testSuccess := true
	var failures []string

	if isErrorTest {
		// For error tests, verify expected errors are present
		for _, expected := range expectedErrors {
			msgs, ok := actualByLine[expected.Line]
			if !ok {
				testSuccess = false
				failures = append(failures, 
					fmt.Sprintf("Expected error on line %d (%q) but got none", expected.Line, expected.Message))
			} else {
				found := false
				if expected.Message == "" {
					found = true
				} else {
					for _, msg := range msgs {
						if strings.Contains(msg, expected.Message) {
							found = true
							break
						}
					}
				}
				
				if !found {
					testSuccess = false
					failures = append(failures, 
						fmt.Sprintf("Expected error on line %d matching %q, but got: %v", expected.Line, expected.Message, msgs))
				}
			}
		}

		// Check for unexpected errors
		for line, msgs := range actualByLine {
			isExpected := false
			for _, exp := range expectedErrors {
				if exp.Line == line {
					isExpected = true
					break
				}
			}
			
			if !isExpected {
				testSuccess = false
				failures = append(failures, 
					fmt.Sprintf("Unexpected error on line %d: %v", line, msgs))
			}
		}

		if testSuccess {
			fmt.Printf("  ✓ Error Verification: PASS (expected errors matched)\n")
		} else {
			fmt.Printf("  ✗ Error Verification: FAIL\n")
			for _, failure := range failures {
				fmt.Printf("    - %s\n", failure)
			}
			failureType := "type checking"
			if !parseSuccess {
				failureType = "parsing"
			}
			return TestResult{Path: path, Passed: false, FailureType: failureType}
		}
	} else {
		// For feature tests, ensure no errors at all
		if len(actualByLine) == 0 {
			fmt.Printf("  ✓ Compilation: PASS\n")
		} else {
			testSuccess = false
			fmt.Printf("  ✗ Compilation: FAIL\n")
			for line, msgs := range actualByLine {
				for _, msg := range msgs {
					fmt.Printf("    - Line %d: %s\n", line, msg)
				}
			}
			failureType := "type checking"
			if !parseSuccess {
				failureType = "parsing"
			}
			return TestResult{Path: path, Passed: false, FailureType: failureType}
		}
	}

	// 4. RUNTIME PHASE (only for feature tests that passed compilation)
	if testSuccess && strings.Contains(path, "features/") {
		if _, err := exec.LookPath("node"); err != nil {
			fmt.Printf("  - Runtime: SKIP (node not found in PATH)\n")
			return TestResult{Path: path, Passed: testSuccess, FailureType: ""}
		}
		e := emitter.New()
		jsCode := e.Emit(program)
		minified := emitter.Minify(jsCode)
		minRatio := 0.0
		if len(jsCode) > 0 {
			minRatio = 100.0 * float64(len(minified)) / float64(len(jsCode))
		}
		fmt.Printf("  - Size: %dB -> %dB (%.2f%%)\n", len(jsCode), len(minified), minRatio)
		
		cmd := exec.Command("node", "-e", jsCode)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("  ✗ Runtime: FAIL\n")
			fmt.Printf("    - Error: %v\n", err)
			if len(output) > 0 {
				fmt.Printf("    - Output: %s\n", string(output))
			}
			return TestResult{Path: path, Passed: false, FailureType: "runtime"}
		} else {
			fmt.Printf("  ✓ Runtime: PASS\n")
		}

		cmdMin := exec.Command("node", "-e", minified)
		outputMin, errMin := cmdMin.CombinedOutput()
		if errMin != nil {
			fmt.Printf("  ✗ Runtime (minified): FAIL\n")
			fmt.Printf("    - Error: %v\n", errMin)
			if len(outputMin) > 0 {
				fmt.Printf("    - Output: %s\n", string(outputMin))
			}
			return TestResult{Path: path, Passed: false, FailureType: "runtime"}
		} else {
			fmt.Printf("  ✓ Runtime (minified): PASS\n")
		}
	}

	return TestResult{Path: path, Passed: testSuccess, FailureType: ""}
}

func parseLineFromParserError(err string) int {
	var line, col int
	n, _ := fmt.Sscanf(err, "[%d:%d]", &line, &col)
	if n < 1 {
		return 0
	}
	return line
}

func parseExpectedErrors(source string) []ExpectedError {
	var errors []ExpectedError
	scanner := bufio.NewScanner(strings.NewReader(source))
	lineNum := 1
	for scanner.Scan() {
		line := scanner.Text()
		if idx := strings.Index(line, "// ERROR:"); idx != -1 {
			msg := strings.TrimSpace(line[idx+9:])
			errors = append(errors, ExpectedError{
				Line:    lineNum,
				Message: msg,
			})
		}
		lineNum++
	}
	return errors
}
