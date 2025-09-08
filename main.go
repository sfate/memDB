package main

import (
	"sync"
)

// Following code provides an in-memory key-value store with a support for transactions
// The key-value store is implemented using a simple map of key-value pairs
// Pointers for data values are used to differentiate between non-existent keys and deleted keys
// Transactions are implemented using a stack of data stores that are copied from the main data store
// Basically Get, Set, and Delete operations are wrappers for InMemoryDatabaseData calls that are
// transaction aware and can be committed or rolled back

// InMemoryDatabase is an interface for a simple in-memory key-value store
type InMemoryDatabase interface {
	Get(key string) (string, bool)
	Set(key, value string)
	Delete(key string)
	StartTransaction()
	Commit()
	Rollback()
}

// InMemoryDatabaseData is a map of key-value pairs stored in memory
type InMemoryDatabaseData map[string]*string

// InMemoryDatabaseImpl is an implementation of InMemoryDatabase
type InMemoryDatabaseImpl struct {
	data            *InMemoryDatabaseData
	transactions    []InMemoryDatabaseTransaction
	transactionLock sync.Mutex
}

// InMemoryDatabaseTransaction is a transaction for InMemoryDatabase
type InMemoryDatabaseTransaction struct {
	data *InMemoryDatabaseData
}

// NewInMemoryDatabase creates a new instance of InMemoryDatabase with an empty data store
func NewInMemoryDatabase() InMemoryDatabase {
	data := make(InMemoryDatabaseData, 0)
	return &InMemoryDatabaseImpl{
		data: &data,
	}
}

// Get retrieves the value for a given key from the data store per transaction
// Once a transaction is started, the data store will be read from the transaction
// until the transaction is committed or rolled back
// If the key does not exist, the second return value will be false
// If the key exists, the second return value will be true
func (d *InMemoryDatabaseImpl) Get(key string) (string, bool) {
	data, _ := d.transactionData()
	return data.Get(key)
}

// Set sets the value for a given key in the data store per transaction
// Once a transaction is started, the data store will be written to the transaction
// until the transaction is committed or rolled back
// If the key does not exist, it will be created
// If the key exists, the value will be updated
func (d *InMemoryDatabaseImpl) Set(key, value string) {
	data, _ := d.transactionData()
	data.Set(key, value)
}

// Delete deletes the value for a given key in the data store per transaction
// Once a transaction is started, the data store will be written to the transaction
// until the transaction is committed or rolled back
// If the key does not exist, nothing will happen
func (d *InMemoryDatabaseImpl) Delete(key string) {
	data, _ := d.transactionData()
	data.Delete(key)
}

// StartTransaction starts a new transaction with a copy of the current data store
// All subsequent reads and writes will be done in the context of the transaction
// until the transaction is committed or rolled back
// Transactions can be nested
func (d *InMemoryDatabaseImpl) StartTransaction() {
	d.transactionLock.Lock()
	defer d.transactionLock.Unlock()

	newTransactionData := make(InMemoryDatabaseData, 0)
	data, _ := d.transactionData()
	for key, value := range *data {
		newTransactionData[key] = value
	}

	transaction := InMemoryDatabaseTransaction{
		data: &newTransactionData,
	}
	d.transactions = append(d.transactions, transaction)
}

// Commit commits the current transaction to the data store
// If there are no transactions, nothing will happen
// If there are transactions, the current transaction will be committed
// and the data store will be updated with the changes
func (d *InMemoryDatabaseImpl) Commit() {
	d.transactionLock.Lock()
	defer d.transactionLock.Unlock()

	if len(d.transactions) == 0 {
		return
	}

	transactionData, transactionIndex := d.transactionData()
	data := *transactionData

	d.transactions = d.transactions[:transactionIndex]

	for key, value := range data {
		if value == nil {
			d.Delete(key)
			continue
		}
		d.Set(key, *value)
	}
}

// Rollback rolls back the current transaction and discards any changes
// If there are no transactions, nothing will happen
// If there are transactions, the current transaction will be rolled back
// and the data store will remain unchanged
// Nested transactions can be rolled back independently
// If a transaction is rolled back, all changes made in that transaction will be discarded
func (d *InMemoryDatabaseImpl) Rollback() {
	d.transactionLock.Lock()
	defer d.transactionLock.Unlock()

	if len(d.transactions) == 0 {
		return
	}

	_, transactionIndex := d.transactionData()
	d.transactions = d.transactions[:transactionIndex]
}

// transactionData returns the data store and the index of the current transaction
// If there are no transactions, the data store will be returned
// If there are transactions, the data store of the current transaction will be returned
// and the index of the current transaction will be returned
// The index of the current transaction can be used to remove transactions from the stack
// and to determine if there are any transactions
// transactionData is a helper function for Get, Set, Delete, Commit, and Rollback
// and should not be called directly, therefore it is not part of the InMemoryDatabase interface
// and not exported
func (d *InMemoryDatabaseImpl) transactionData() (*InMemoryDatabaseData, int) {
	lastTransactionIndex := len(d.transactions) - 1

	data := d.data
	if lastTransactionIndex > -1 {
		transaction := d.transactions[lastTransactionIndex]
		data = transaction.data
	}

	return data, lastTransactionIndex
}

// Get retrieves the value for a given key from the data store
// If the key does not exist, the second return value will be false and the same behaviour applies
// to a condition when value is nil
// If the key exists, the second return value will be true
func (data *InMemoryDatabaseData) Get(key string) (string, bool) {
	value, ok := (*data)[key]
	if value == nil {
		return "", false
	}
	return *value, ok
}

// Set sets the value for a given key in the data store
// If the key does not exist, it will be created
// If the key exists, the value will be updated
func (data *InMemoryDatabaseData) Set(key string, value string) {
	(*data)[key] = &value
}

// Delete deletes the value for a given key in the data store
// If the key does not exist, nothing will happen
// If the key exists, it's value will be set to nil
// Deleted keys will be ignored by Get
// Deleted keys will be removed from the data store when a transaction is committed
func (data *InMemoryDatabaseData) Delete(key string) {
	(*data)[key] = nil
}
