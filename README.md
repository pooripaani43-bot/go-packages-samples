# Go Standard Packages - Sample Programs

A comprehensive collection of practical examples demonstrating the usage of essential Go standard library packages.

## 📚 Package Examples Included

1. **bufio** - Buffered I/O operations
2. **errors** - Error handling and creation
3. **log** - Logging functionality
4. **net/http** - HTTP server and client
5. **encoding/json** - JSON encoding/decoding
6. **database/sql** - Database operations
7. **sync** - Concurrency primitives
8. **testing** - Unit testing and benchmarks

## 🚀 Getting Started

### Prerequisites

- Go 1.20 or higher
- For database examples: SQLite driver

### Installation

```bash
# Clone or download this repository
cd go-packages-samples

# Initialize Go module
go mod init go-packages-samples

# For database/sql examples, install SQLite driver
go get github.com/mattn/go-sqlite3
```

## 📖 Running the Examples

### Individual Programs

```bash
# Run any example
go run 01-bufio/main.go
go run 02-errors/main.go
go run 03-log/main.go
go run 04-http/main.go
go run 05-json/main.go
go run 06-database/main.go
go run 07-sync/main.go
```

### Testing Examples

```bash
# Run tests
cd 08-testing
go test -v

# Run with coverage
go test -cover

# Run benchmarks
go test -bench=.
```

## 📂 Project Structure

```
go-packages-samples/
├── 01-bufio/          # Buffered reading/writing examples
├── 02-errors/         # Error handling patterns
├── 03-log/            # Logging examples
├── 04-http/           # HTTP server/client examples
├── 05-json/           # JSON marshaling/unmarshaling
├── 06-database/       # Database CRUD operations
├── 07-sync/           # Concurrency examples
├── 08-testing/        # Unit testing examples
├── go.mod             # Go module file
└── README.md          # This file
```

## 🎯 What You'll Learn

- **bufio**: Efficient I/O with buffering, reading user input, file operations
- **errors**: Creating custom errors, error wrapping, error checking with `errors.Is()`
- **log**: Standard logging, custom loggers, logging to files
- **net/http**: Building HTTP servers, routing, middleware, making HTTP requests
- **encoding/json**: Marshaling structs to JSON, unmarshaling JSON to structs, working with JSON files
- **database/sql**: CRUD operations, prepared statements, transactions, connection pooling
- **sync**: WaitGroups, Mutexes, RWMutex, sync.Once, sync.Pool for safe concurrent access
- **testing**: Writing unit tests, table-driven tests, benchmarks, parallel tests

## 💡 Best Practices Demonstrated

- ✅ Proper error handling
- ✅ Resource cleanup with `defer`
- ✅ Safe concurrent access patterns
- ✅ Table-driven tests
- ✅ Structured logging
- ✅ HTTP middleware patterns
- ✅ Database transaction management
- ✅ JSON struct tags

## 📝 Notes

- All examples are production-ready and follow Go best practices
- Each example is self-contained and can run independently
- Comments explain key concepts and patterns
- Error handling is demonstrated throughout

## 🤝 Contributing

Feel free to add more examples or improve existing ones!

## 📄 License

This project is open source and available for learning purposes.
