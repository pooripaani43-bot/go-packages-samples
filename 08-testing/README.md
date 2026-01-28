# Testing Package Examples

This directory demonstrates various testing patterns in Go.

## Running Tests

```bash
# Run all tests
go test

# Run with verbose output
go test -v

# Run specific test
go test -run TestAdd

# Run tests with coverage
go test -cover

# Generate coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=.

# Run benchmarks with memory stats
go test -bench=. -benchmem

# Run parallel tests only
go test -run Parallel
```

## Test Types Demonstrated

1. **Basic Tests** - `TestAdd()`
2. **Table-Driven Tests** - `TestSubtract()`
3. **Error Handling Tests** - `TestDivide()`
4. **Parallel Tests** - `TestIsEvenParallel()`
5. **Benchmark Tests** - `BenchmarkAdd()`, `BenchmarkMultiply()`
6. **Example Tests** - `ExampleAdd()`, `ExampleMultiply()`
7. **Test Setup/Teardown** - `TestMain()`

## Expected Output

When you run `go test -v`, you should see all tests passing:

```
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
=== RUN   TestSubtract
=== RUN   TestSubtract/positive_numbers
=== RUN   TestSubtract/negative_result
--- PASS: TestSubtract (0.00s)
...
PASS
ok      go-packages-samples/08-testing  0.123s
```
