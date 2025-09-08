# memDB

An in-memory key-value database for Go with transaction support.

## Description

memDB is a lightweight, thread-safe, pure Go library that provides an in-memory key-value store with support for nested transactions. It is ideal for prototyping, testing, or any scenario where you need a fast, temporary data store with transactional behavior, without the complexity of a full database.

## Features

- Simple key-value storage
- Full transaction support: Start, Commit, Rollback
- Nested transactions
- Thread-safe operations
- Easy integration as a library


## Usage

```go
package main
import (
	"fmt"
    "github.com/sfate/memDB"
)
// Assume main.go contents are included here

func main() {
	db := NewInMemoryDatabase()

	// Set key-value
	db.Set("foo", "bar")

	// Get value
	value, ok := db.Get("foo")
	if ok {
		fmt.Println("Value:", value) // Output: Value: bar
	}

	// Delete key
	db.Delete("foo")
	_, ok = db.Get("foo")
	fmt.Println("Deleted?:", !ok) // Output: Deleted?: true

	// Transactions
	db.Set("count", "1")
	db.StartTransaction()
	 db.Set("count", "2")
	 value, _ = db.Get("count")
	 fmt.Println("In transaction:", value) // Output: In transaction: 2

	 db.Rollback()
	 value, _ = db.Get("count")
	 fmt.Println("After rollback:", value) // Output: After rollback: 1

	 db.StartTransaction()
	 db.Set("count", "3")
	 db.Commit()
	 value, _ = db.Get("count")
	 fmt.Println("After commit:", value) // Output: After commit: 3
}
```

## API Reference

### InMemoryDatabase Interface
- `Get(key string) (string, bool)` – Get value for a key
- `Set(key, value string)` – Set value for a key
- `Delete(key string)` – Delete a key
- `StartTransaction()` – Begin a transaction
- `Commit()` – Commit current transaction
- `Rollback()` – Rollback current transaction

## License
MIT

