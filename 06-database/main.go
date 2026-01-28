package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	fmt.Println("=== Database/SQL Package Examples ===\n")

	// Open database connection
	db, err := sql.Open("sqlite3", "./users.db")
	if err != nil {
		log.Fatal("Error opening database:", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatal("Error connecting to database:", err)
	}
	fmt.Println("✓ Database connection established\n")

	// Create table
	createTable(db)

	// Insert data
	fmt.Println("--- Inserting Users ---")
	insertUser(db, "Alice Johnson", "alice@example.com", 30)
	insertUser(db, "Bob Smith", "bob@example.com", 25)
	insertUser(db, "Charlie Brown", "charlie@example.com", 35)
	insertUser(db, "Diana Prince", "diana@example.com", 28)
	fmt.Println()

	// Query single row
	fmt.Println("--- Query Single User ---")
	user, err := getUserByID(db, 1)
	if err != nil {
		log.Println("Error getting user:", err)
	} else {
		fmt.Printf("User ID %d: %s (%s), Age: %d\n", user.ID, user.Name, user.Email, user.Age)
	}
	fmt.Println()

	// Query multiple rows
	fmt.Println("--- Query All Users ---")
	users, err := getAllUsers(db)
	if err != nil {
		log.Fatal("Error getting users:", err)
	}

	for _, u := range users {
		fmt.Printf("ID: %d | Name: %-20s | Email: %-25s | Age: %d\n",
			u.ID, u.Name, u.Email, u.Age)
	}
	fmt.Println()

	// Update
	fmt.Println("--- Update User ---")
	updateUser(db, 1, "Alice Johnson-Smith", 31)
	fmt.Println()

	// Query with condition
	fmt.Println("--- Query Users Above Age 30 ---")
	olderUsers, err := getUsersByAgeAbove(db, 30)
	if err != nil {
		log.Println("Error getting users:", err)
	} else {
		for _, u := range olderUsers {
			fmt.Printf("ID: %d | Name: %s | Age: %d\n", u.ID, u.Name, u.Age)
		}
	}
	fmt.Println()

	// Transaction example
	fmt.Println("--- Transaction Example ---")
	transactionExample(db)
	fmt.Println()

	// Delete
	fmt.Println("--- Delete User ---")
	deleteUser(db, 4)
	fmt.Println()

	// Final count
	count, _ := getUserCount(db)
	fmt.Printf("Total users in database: %d\n", count)
}

func createTable(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		age INTEGER
	)`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Error creating table:", err)
	}
	fmt.Println("✓ Table 'users' ready")
}

func insertUser(db *sql.DB, name, email string, age int) {
	query := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
	result, err := db.Exec(query, name, email, age)
	if err != nil {
		log.Println("Error inserting user:", err)
		return
	}

	id, _ := result.LastInsertId()
	fmt.Printf("✓ Inserted user '%s' with ID: %d\n", name, id)
}

func getUserByID(db *sql.DB, id int) (User, error) {
	var user User
	query := "SELECT id, name, email, age FROM users WHERE id = ?"
	err := db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Age)
	return user, err
}

func getAllUsers(db *sql.DB) ([]User, error) {
	query := "SELECT id, name, email, age FROM users ORDER BY id"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func getUsersByAgeAbove(db *sql.DB, minAge int) ([]User, error) {
	query := "SELECT id, name, email, age FROM users WHERE age > ? ORDER BY age DESC"
	rows, err := db.Query(query, minAge)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func updateUser(db *sql.DB, id int, name string, age int) {
	query := "UPDATE users SET name = ?, age = ? WHERE id = ?"
	result, err := db.Exec(query, name, age, id)
	if err != nil {
		log.Println("Error updating user:", err)
		return
	}

	rows, _ := result.RowsAffected()
	fmt.Printf("✓ Updated user ID %d (%d rows affected)\n", id, rows)
}

func deleteUser(db *sql.DB, id int) {
	query := "DELETE FROM users WHERE id = ?"
	result, err := db.Exec(query, id)
	if err != nil {
		log.Println("Error deleting user:", err)
		return
	}

	rows, _ := result.RowsAffected()
	fmt.Printf("✓ Deleted user ID %d (%d rows affected)\n", id, rows)
}

func transactionExample(db *sql.DB) {
	tx, err := db.Begin()
	if err != nil {
		log.Fatal("Error starting transaction:", err)
	}

	// First insert
	_, err = tx.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
		"Transaction User 1", "tx1@example.com", 40)
	if err != nil {
		tx.Rollback()
		log.Println("Transaction rolled back:", err)
		return
	}

	// Second insert
	_, err = tx.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
		"Transaction User 2", "tx2@example.com", 45)
	if err != nil {
		tx.Rollback()
		log.Println("Transaction rolled back:", err)
		return
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Println("Error committing transaction:", err)
		return
	}

	fmt.Println("✓ Transaction completed successfully (2 users inserted)")
}

func getUserCount(db *sql.DB) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM users"
	err := db.QueryRow(query).Scan(&count)
	return count, err
}
