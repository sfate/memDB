package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInMemoryDatabase(t *testing.T) {
	t.Run("basic flow", func(t *testing.T) {
		db := NewInMemoryDatabase()

		// verify that storage does not have key/value pair
		value, ok := db.Get("key")
		require.False(t, ok)
		require.Empty(t, value)

		// set key/value pair
		db.Set("key", "value")

		// verify that storage has key/value pair
		value, ok = db.Get("key")
		require.True(t, ok)
		require.Equal(t, "value", value)

		// delete key/value pair
		db.Delete("key")

		// verify that storage does not have key/value pair
		value, ok = db.Get("key")
		require.False(t, ok)
		require.Empty(t, value)
	})

	// NOTE: test cases below are taken from examples section
	t.Run("transaction flow", func(t *testing.T) {
		db := NewInMemoryDatabase()

		db.Set("key1", "value1")
		db.StartTransaction()
		db.Set("key1", "value2")
		db.Commit()

		value, ok := db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)
	})

	t.Run("rollback flow", func(t *testing.T) {
		db := NewInMemoryDatabase()

		db.Set("key1", "value1")
		db.StartTransaction()
		value, ok := db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value1", value)

		db.Set("key1", "value2")
		value, ok = db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)
		db.Rollback()

		value, ok = db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value1", value)
	})

	t.Run("nested transaction flow", func(t *testing.T) {
		db := NewInMemoryDatabase()

		db.Set("key1", "value1")
		db.StartTransaction()
		db.Set("key1", "value2")
		value, ok := db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)

		db.StartTransaction()
		value, ok = db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)

		db.Delete("key1")
		db.Commit()
		value, ok = db.Get("key1")
		require.False(t, ok)
		require.Empty(t, value)

		db.Commit()
		value, ok = db.Get("key1")
		require.False(t, ok)
		require.Empty(t, value)
	})

	t.Run("nested transaction with rollback flow", func(t *testing.T) {
		db := NewInMemoryDatabase()

		db.Set("key1", "value1")
		db.StartTransaction()
		db.Set("key1", "value2")
		value, ok := db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)

		db.StartTransaction()
		value, ok = db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)

		db.Delete("key1")
		db.Rollback()
		value, ok = db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)

		db.Commit()
		db.Get("key1")
		require.True(t, ok)
		require.Equal(t, "value2", value)
	})
}
