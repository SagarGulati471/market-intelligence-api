package db

type IDBInterface interface {
	// Define the methods that your DB wrapper should implement here
	Connect() error
	Close() error
	ExecuteQuery(query string, args ...interface{}) (interface{}, error)
	Fetch(query string, args ...interface{}) (interface{}, error)
}
