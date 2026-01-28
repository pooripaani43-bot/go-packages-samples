package main

import "fmt"

// Add returns the sum of two integers
func Add(a, b int) int {
	return a + b
}

// Subtract returns the difference between two integers
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns the product of two integers
func Multiply(a, b int) int {
	return a * b
}

// Divide returns the quotient of two integers
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// IsEven returns true if the number is even
func IsEven(n int) bool {
	return n%2 == 0
}

// Factorial calculates the factorial of a number
func Factorial(n int) int {
	if n < 0 {
		return -1
	}
	if n == 0 || n == 1 {
		return 1
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

func main() {
	fmt.Println("=== Math Utils ===")
	fmt.Println("This package provides basic math utilities.")
	fmt.Println("Run 'go test' to execute the tests.")
	fmt.Println("\nExamples:")
	fmt.Printf("Add(2, 3) = %d\n", Add(2, 3))
	fmt.Printf("Multiply(4, 5) = %d\n", Multiply(4, 5))
	
	result, err := Divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Divide(10, 2) = %d\n", result)
	}
	
	fmt.Printf("IsEven(4) = %v\n", IsEven(4))
	fmt.Printf("Factorial(5) = %d\n", Factorial(5))
}
