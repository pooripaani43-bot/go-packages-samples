package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Sync Package Examples ===\n")

	waitGroupExample()
	mutexExample()
	rwMutexExample()
	onceExample()
	poolExample()

	fmt.Println("\n✓ All concurrency examples completed!")
}

// Example 1: Using WaitGroup
func waitGroupExample() {
	fmt.Println("--- WaitGroup Example ---")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("  Worker %d starting\n", id)
			time.Sleep(time.Millisecond * 100)
			fmt.Printf("  Worker %d done\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("✓ All workers completed\n")
}

// Example 2: Using Mutex for safe concurrent access
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func mutexExample() {
	fmt.Println("--- Mutex Example ---")
	counter := SafeCounter{}
	var wg sync.WaitGroup

	// Launch 1000 goroutines incrementing the counter
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}

	wg.Wait()
	fmt.Printf("✓ Final count (expected 1000): %d\n\n", counter.Value())
}

// Example 3: Using RWMutex
type DataStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewDataStore() *DataStore {
	return &DataStore{
		data: make(map[string]string),
	}
}

func (ds *DataStore) Write(key, value string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.data[key] = value
}

func (ds *DataStore) Read(key string) string {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.data[key]
}

func rwMutexExample() {
	fmt.Println("--- RWMutex Example ---")
	store := NewDataStore()
	var wg sync.WaitGroup

	// Writers
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", id)
			value := fmt.Sprintf("value%d", id)
			store.Write(key, value)
			fmt.Printf("  Writer %d: wrote %s=%s\n", id, key, value)
		}(i)
	}

	// Wait for writers to complete
	time.Sleep(time.Millisecond * 50)

	// Readers (can read concurrently)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", id%3)
			value := store.Read(key)
			fmt.Printf("  Reader %d: read %s=%s\n", id, key, value)
		}(i)
	}

	wg.Wait()
	fmt.Println("✓ RWMutex allows multiple concurrent readers\n")
}

// Example 4: Using Once
var once sync.Once
var initialized bool

func initialize() {
	initialized = true
	fmt.Println("  → Initialization performed (this happens only once)")
}

func onceExample() {
	fmt.Println("--- Once Example ---")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("  Goroutine %d calling initialization\n", id)
			once.Do(initialize)
		}(i)
	}

	wg.Wait()
	fmt.Println("✓ sync.Once ensures initialization runs exactly once\n")
}

// Example 5: Using Pool
func poolExample() {
	fmt.Println("--- Pool Example ---")

	type Buffer struct {
		data []byte
	}

	pool := sync.Pool{
		New: func() interface{} {
			fmt.Println("  → Creating new buffer object")
			return &Buffer{data: make([]byte, 1024)}
		},
	}

	// Get objects from pool (will create new ones)
	buffer1 := pool.Get().(*Buffer)
	fmt.Println("  Got buffer 1 from pool")

	buffer2 := pool.Get().(*Buffer)
	fmt.Println("  Got buffer 2 from pool")

	// Use buffers
	copy(buffer1.data, []byte("Hello"))
	copy(buffer2.data, []byte("World"))

	// Put objects back into pool
	pool.Put(buffer1)
	pool.Put(buffer2)
	fmt.Println("  Returned buffers to pool")

	// Reuse objects from pool
	buffer3 := pool.Get().(*Buffer)
	fmt.Println("  Got buffer 3 from pool (reused)")

	fmt.Println("✓ sync.Pool helps reduce memory allocations by reusing objects\n")
}
