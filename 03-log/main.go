package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("=== Log Package Examples ===\n")

	// Example 1: Standard logging
	standardLogging()

	// Example 2: Custom logger with prefix and flags
	customLogger()

	// Example 3: Logging to a file
	fileLogging()

	// Example 4: Different log levels simulation
	logLevels()
}

func standardLogging() {
	fmt.Println("--- Standard Logging ---")
	log.Println("This is a standard log message")
	log.Printf("User %s logged in at timestamp %d\n", "Alice", 1706428800)
	fmt.Println()
}

func customLogger() {
	fmt.Println("--- Custom Logger ---")

	// Create logger with custom prefix and flags
	customLog := log.New(
		os.Stdout,
		"APP: ",
		log.Ldate|log.Ltime|log.Lshortfile,
	)

	customLog.Println("Application started")
	customLog.Println("Processing request...")
	customLog.Println("Request completed successfully")
	fmt.Println()
}

func fileLogging() {
	fmt.Println("--- File Logging ---")

	// Create or open log file
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}
	defer file.Close()

	// Create file logger
	fileLogger := log.New(file, "FILE_LOG: ", log.Ldate|log.Ltime)
	fileLogger.Println("Application started")
	fileLogger.Println("Database connection established")
	fileLogger.Println("Server listening on port 8080")

	fmt.Println("✓ Logs written to app.log")
	fmt.Println()
}

func logLevels() {
	fmt.Println("--- Log Levels Simulation ---")

	// INFO level
	infoLog := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	infoLog.Println("Server started successfully")

	// WARNING level
	warnLog := log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile)
	warnLog.Println("High memory usage detected")

	// ERROR level
	errorLog := log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLog.Println("Failed to connect to database")

	fmt.Println()
	fmt.Println("Note: log.Fatal() and log.Panic() are not demonstrated as they terminate the program")
}
