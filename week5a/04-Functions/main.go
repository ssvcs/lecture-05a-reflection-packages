// Function demonstration:
// 1. Anonymous function
// 2. Function returning function
// 3. Variadic functions
// 4. Defer
package main

import (
	"fmt"
	"strings"
	"time"
)

// 1. VARIADIC FUNCTION: Accepts any number of strings to log status
func LogAction(prefix string, steps ...string) {
	fmt.Printf("[%s] %s\n", prefix, strings.Join(steps, " -> "))
}

// 2. FUNCTION RETURNING A FUNCTION: A "Wrapper" that handles timing
func CreateExecutionWrapper(name string) func() {
	start := time.Now()
	fmt.Printf("--- Starting Task: %s ---\n", name)

	// Returns a closure that "remembers" the start time
	return func() {
		fmt.Printf("--- Completed %s in %v ---\n", name, time.Since(start))
	}
}

// 3. FUNCTION TAKING A FUNCTION: The engine that executes custom logic
func SecureRunner(taskName string, taskLogic func(int) bool) {
	// Setup the timing wrapper
	finish := CreateExecutionWrapper(taskName)

	// 4. DEFER: Ensure the "finish" function runs even if logic fails
	defer finish()

	LogAction("SECURITY", "Verifying permissions", "Running logic")

	// Execute the function passed as an argument
	success := taskLogic(42) // Passing a dummy ID

	if success {
		LogAction("SUCCESS", "Task completed without errors")
	} else {
		LogAction("FAIL", "Task logic returned false")
	}
}

func main() {
	// Use the Runner with an ANONYMOUS FUNCTION passed as an argument
	SecureRunner("Data-Cleanup", func(id int) bool {
		fmt.Printf("Processing record ID: %d...\n", id)
		time.Sleep(500 * time.Millisecond)

		// Logic: return true if processing succeeded
		return id > 0
	})
}
