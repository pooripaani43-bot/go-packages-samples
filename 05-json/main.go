package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

// User struct with JSON tags
type User struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Age      int      `json:"age,omitempty"` // omit if zero value
	Tags     []string `json:"tags"`
	IsActive bool     `json:"is_active"`
}

// Response struct
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    User   `json:"data"`
}

// Product struct for additional examples
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	InStock     bool    `json:"in_stock"`
	Description string  `json:"description,omitempty"`
}

func main() {
	fmt.Println("=== JSON Encoding/Decoding Examples ===\n")

	// Example 1: Marshaling (struct to JSON)
	marshalingExample()

	// Example 2: Unmarshaling (JSON to struct)
	unmarshalingExample()

	// Example 3: Pretty printing
	prettyPrintExample()

	// Example 4: Working with JSON files
	fileOperationsExample()

	// Example 5: Working with arrays
	arrayExample()

	// Example 6: Handling unknown JSON structure
	dynamicJSONExample()
}

func marshalingExample() {
	fmt.Println("--- Marshaling (Struct to JSON) ---")

	user := User{
		ID:       1,
		Name:     "Alice Smith",
		Email:    "alice@example.com",
		Age:      30,
		Tags:     []string{"golang", "developer", "backend"},
		IsActive: true,
	}

	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Fatal("Error marshaling:", err)
	}

	fmt.Println("Compact JSON:")
	fmt.Println(string(jsonData))
	fmt.Println()
}

func unmarshalingExample() {
	fmt.Println("--- Unmarshaling (JSON to Struct) ---")

	jsonString := `{
		"id": 2,
		"name": "Bob Jones",
		"email": "bob@example.com",
		"tags": ["rust", "systems"],
		"is_active": false
	}`

	var user User
	err := json.Unmarshal([]byte(jsonString), &user)
	if err != nil {
		log.Fatal("Error unmarshaling:", err)
	}

	fmt.Printf("Unmarshaled User: %+v\n", user)
	fmt.Printf("Name: %s, Email: %s, Active: %v\n", user.Name, user.Email, user.IsActive)
	fmt.Println()
}

func prettyPrintExample() {
	fmt.Println("--- Pretty Printing JSON ---")

	user := User{
		ID:       3,
		Name:     "Charlie Brown",
		Email:    "charlie@example.com",
		Age:      25,
		Tags:     []string{"python", "data-science"},
		IsActive: true,
	}

	prettyJSON, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling:", err)
	}

	fmt.Println(string(prettyJSON))
	fmt.Println()
}

func fileOperationsExample() {
	fmt.Println("--- JSON File Operations ---")

	// Write to file
	response := Response{
		Success: true,
		Message: "User retrieved successfully",
		Data: User{
			ID:       4,
			Name:     "Diana Prince",
			Email:    "diana@example.com",
			Age:      28,
			Tags:     []string{"javascript", "frontend"},
			IsActive: true,
		},
	}

	file, err := os.Create("response.json")
	if err != nil {
		log.Fatal("Error creating file:", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(response); err != nil {
		log.Fatal("Error encoding to file:", err)
		file.Close()
		return
	}
	file.Close()

	fmt.Println("✓ JSON written to response.json")

	// Read from file
	file, err = os.Open("response.json")
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	defer file.Close()

	var readResponse Response
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&readResponse); err != nil {
		log.Fatal("Error decoding from file:", err)
	}

	fmt.Printf("✓ Read from file: Success=%v, Message=%s, User=%s\n",
		readResponse.Success, readResponse.Message, readResponse.Data.Name)
	fmt.Println()
}

func arrayExample() {
	fmt.Println("--- Working with JSON Arrays ---")

	products := []Product{
		{ID: 1, Name: "Laptop", Price: 999.99, InStock: true},
		{ID: 2, Name: "Mouse", Price: 29.99, InStock: true},
		{ID: 3, Name: "Keyboard", Price: 79.99, InStock: false},
	}

	jsonData, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling:", err)
	}

	fmt.Println("Products JSON:")
	fmt.Println(string(jsonData))
	fmt.Println()
}

func dynamicJSONExample() {
	fmt.Println("--- Dynamic JSON (map[string]interface{}) ---")

	jsonString := `{
		"status": "success",
		"count": 42,
		"active": true,
		"metadata": {
			"version": "1.0",
			"timestamp": 1706428800
		}
	}`

	var data map[string]interface{}
	err := json.Unmarshal([]byte(jsonString), &data)
	if err != nil {
		log.Fatal("Error unmarshaling:", err)
	}

	fmt.Println("Dynamic JSON data:")
	fmt.Printf("Status: %v\n", data["status"])
	fmt.Printf("Count: %.0f\n", data["count"])
	fmt.Printf("Active: %v\n", data["active"])

	if metadata, ok := data["metadata"].(map[string]interface{}); ok {
		fmt.Printf("Metadata Version: %v\n", metadata["version"])
	}
	fmt.Println()
}
