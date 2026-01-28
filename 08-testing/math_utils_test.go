package main

import (
	"fmt"
	"os"
	"testing"
)

// Basic test
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}
}

// Table-driven test
func TestSubtract(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 10, 5, 5},
		{"negative result", 5, 10, -5},
		{"zero", 5, 5, 0},
		{"negative numbers", -5, -3, -2},
		{"large numbers", 1000, 500, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Subtract(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Subtract(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// Testing with error handling
func TestDivide(t *testing.T) {
	// Normal case
	result, err := Divide(10, 2)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != 5 {
		t.Errorf("Divide(10, 2) = %d; want 5", result)
	}

	// Error case - division by zero
	_, err = Divide(10, 0)
	if err == nil {
		t.Error("Expected error for division by zero, got nil")
	}

	// Another normal case
	result, err = Divide(100, 4)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != 25 {
		t.Errorf("Divide(100, 4) = %d; want 25", result)
	}
}

// Test multiple scenarios for Multiply
func TestMultiply(t *testing.T) {
	testCases := []struct {
		a, b, want int
	}{
		{2, 3, 6},
		{-2, 3, -6},
		{0, 5, 0},
		{-4, -5, 20},
	}

	for _, tc := range testCases {
		got := Multiply(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Multiply(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// Test IsEven function
func TestIsEven(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{2, true},
		{3, false},
		{0, true},
		{-2, true},
		{-3, false},
		{100, true},
		{101, false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("IsEven(%d)", tt.input), func(t *testing.T) {
			result := IsEven(tt.input)
			if result != tt.expected {
				t.Errorf("IsEven(%d) = %v; want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Parallel test
func TestIsEvenParallel(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{2, true},
		{3, false},
		{100, true},
		{101, false},
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(fmt.Sprintf("IsEven(%d)", tt.input), func(t *testing.T) {
			t.Parallel() // Run this test in parallel
			result := IsEven(tt.input)
			if result != tt.expected {
				t.Errorf("IsEven(%d) = %v; want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Test Factorial function
func TestFactorial(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 1},
		{1, 1},
		{5, 120},
		{6, 720},
		{-1, -1},
	}

	for _, tt := range tests {
		result := Factorial(tt.input)
		if result != tt.expected {
			t.Errorf("Factorial(%d) = %d; want %d", tt.input, result, tt.expected)
		}
	}
}

// Benchmark test for Add
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(10, 20)
	}
}

// Benchmark test for Multiply
func BenchmarkMultiply(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Multiply(123, 456)
	}
}

// Benchmark test for Factorial
func BenchmarkFactorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Factorial(10)
	}
}

// Example test (used for documentation)
func ExampleAdd() {
	result := Add(2, 3)
	fmt.Println(result)
	// Output: 5
}

func ExampleMultiply() {
	result := Multiply(4, 5)
	fmt.Println(result)
	// Output: 20
}

func ExampleIsEven() {
	fmt.Println(IsEven(4))
	fmt.Println(IsEven(7))
	// Output:
	// true
	// false
}

// Test with setup and teardown
func TestMain(m *testing.M) {
	// Setup
	fmt.Println("Setup: Running test suite...")

	// Run tests
	exitCode := m.Run()

	// Teardown
	fmt.Println("Teardown: Test suite completed")

	os.Exit(exitCode)
}
