# Quick Start Guide

## Setup

1. **Install Go** (if not already installed)
   - Download from: https://golang.org/dl/
   - Verify installation: `go version`

2. **Navigate to the project**
   ```bash
   cd go-packages-samples
   ```

3. **Install dependencies**
   ```bash
   go mod tidy
   ```

## Running Examples

### 1. Bufio Example
```bash
cd 01-bufio
go run main.go
# You'll be prompted to enter your name
```

### 2. Errors Example
```bash
cd 02-errors
go run main.go
```

### 3. Log Example
```bash
cd 03-log
go run main.go
# Check app.log file after running
```

### 4. HTTP Server Example
```bash
cd 04-http
go run main.go
# Server will start on http://localhost:8080
# Open browser and visit the endpoints
# Press Ctrl+C to stop
```

### 5. JSON Example
```bash
cd 05-json
go run main.go
# Check response.json file after running
```

### 6. Database Example
```bash
cd 06-database
go run main.go
# Will create users.db SQLite database
```

### 7. Sync (Concurrency) Example
```bash
cd 07-sync
go run main.go
```

### 8. Testing Example
```bash
cd 08-testing

# Run the main program
go run math_utils.go

# Run all tests
go test -v

# Run benchmarks
go test -bench=.

# Run with coverage
go test -cover
```

## Testing All Examples

You can quickly test if all examples work:

```bash
# From the project root
for dir in 01-bufio 02-errors 03-log 05-json 06-database 07-sync; do
  echo "Testing $dir..."
  cd $dir && go run main.go && cd ..
done

# For testing package
cd 08-testing && go test && cd ..
```

## Tips

- **HTTP Server**: The server runs indefinitely. Press Ctrl+C to stop it.
- **Database**: The SQLite database file (`users.db`) will be created in `06-database/`
- **Generated Files**: Check `.gitignore` for files that are created but not tracked
- **Logs**: Some examples create log files (`app.log`, `output.txt`, etc.)

## Common Issues

**Issue**: `go: cannot find main module`
**Solution**: Make sure you're in the project directory and run `go mod init go-packages-samples`

**Issue**: `undefined: sqlite3`
**Solution**: Run `go get github.com/mattn/go-sqlite3`

**Issue**: HTTP server address already in use
**Solution**: Another process is using port 8080. Stop it or change the port in `04-http/main.go`

## Learning Path

Recommended order to study the examples:

1. Start with **errors** and **log** (fundamental concepts)
2. Then **bufio** (I/O operations)
3. Next **json** (data serialization)
4. Move to **http** (web services)
5. Then **database** (data persistence)
6. Study **sync** (concurrent programming)
7. Finally **testing** (quality assurance)

Enjoy learning Go! 🚀
