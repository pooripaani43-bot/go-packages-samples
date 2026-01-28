package main

import (
	"errors"
	"fmt"
)

// Define custom errors
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized access")
	ErrInvalidInput = errors.New("invalid input provided")
	ErrDatabase     = errors.New("database error")
)

// Custom error type with additional context
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

func main() {
	fmt.Println("=== Error Package Examples ===\n")

	// Example 1: Basic error creation and handling
	basicErrorHandling()

	// Example 2: Error wrapping
	errorWrapping()

	// Example 3: Error checking with errors.Is()
	errorChecking()

	// Example 4: Custom error types with errors.As()
	customErrorTypes()
}

func basicErrorHandling() {
	fmt.Println("--- Basic Error Handling ---")

	user, err := findUser(-5)
	if err != nil {
		fmt.Println("❌ Error:", err)
	} else {
		fmt.Println("✓ User found:", user)
	}

	user, err = findUser(1)
	if err != nil {
		fmt.Println("❌ Error:", err)
	} else {
		fmt.Println("✓ User found:", user)
	}
	fmt.Println()
}

func errorWrapping() {
	fmt.Println("--- Error Wrapping ---")

	err := performDatabaseOperation()
	if err != nil {
		fmt.Println("❌ Operation failed:", err)
		fmt.Println("Is database error?", errors.Is(err, ErrDatabase))
	}
	fmt.Println()
}

func errorChecking() {
	fmt.Println("--- Error Checking with errors.Is() ---")

	err := validateUser("", "test@example.com")
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			fmt.Println("❌ Invalid input detected:", err)
		}
	}
	fmt.Println()
}

func customErrorTypes() {
	fmt.Println("--- Custom Error Types with errors.As() ---")

	err := validateAge(-5)
	if err != nil {
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("❌ Validation failed!\n")
			fmt.Printf("   Field: %s\n", validationErr.Field)
			fmt.Printf("   Message: %s\n", validationErr.Message)
		}
	}
	fmt.Println()
}

// Helper functions
func findUser(id int) (string, error) {
	if id < 0 {
		return "", fmt.Errorf("invalid user ID %d: %w", id, ErrInvalidInput)
	}

	if id != 1 {
		return "", ErrNotFound
	}

	return "John Doe", nil
}

func performDatabaseOperation() error {
	// Simulate a database error
	err := ErrDatabase
	return fmt.Errorf("failed to query users table: %w", err)
}

func validateUser(name, email string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty: %w", ErrInvalidInput)
	}
	return nil
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			Field:   "age",
			Message: "age cannot be negative",
		}
	}
	return nil
}
