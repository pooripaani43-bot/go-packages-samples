package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("=== Bufio Package Examples ===\n")

	// Example 1: Reading user input line by line
	readUserInput()

	// Example 2: Writing to a file with buffering
	writeToFile()

	// Example 3: Reading from a file with buffering
	readFromFile()

	// Example 4: Scanner for tokenizing input
	scannerExample()
}

func readUserInput() {
	fmt.Println("--- Reading User Input ---")
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")

	name, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	name = strings.TrimSpace(name)
	fmt.Printf("Hello, %s!\n\n", name)
}

func writeToFile() {
	fmt.Println("--- Writing to File with Buffering ---")
	file, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	writer.WriteString("Line 1: Hello, World!\n")
	writer.WriteString("Line 2: Bufio is efficient\n")
	writer.WriteString("Line 3: Don't forget to flush!\n")

	// Important: flush to ensure data is written
	if err := writer.Flush(); err != nil {
		fmt.Println("Error flushing writer:", err)
		return
	}

	fmt.Println("✓ Data written to output.txt\n")
}

func readFromFile() {
	fmt.Println("--- Reading from File with Buffering ---")
	file, err := os.Open("output.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	lineNum := 1

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break // EOF or error
		}
		fmt.Printf("Line %d: %s", lineNum, line)
		lineNum++
	}
	fmt.Println()
}

func scannerExample() {
	fmt.Println("--- Scanner Example (Word by Word) ---")
	text := "Go is awesome for concurrent programming"
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Split(bufio.ScanWords)

	wordCount := 0
	for scanner.Scan() {
		wordCount++
		fmt.Printf("Word %d: %s\n", wordCount, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning:", err)
	}
}
