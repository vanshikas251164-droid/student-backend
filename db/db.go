package db

import (
	"database/sql" // Go's built-in tool to talk to databases
	"fmt"          // used for printing errors
	"log"          // used for logging errors
	"os"           // used to read .env variables

	_ "github.com/lib/pq" // this is the PostgreSQL driver
)

// DB is a variable that holds our database connection
// other files will use this to run queries
var DB *sql.DB

// Connect opens the connection to PostgreSQL
func Connect() {
	// Read the database URL from environment variable
	connStr := os.Getenv("DATABASE_URL")

	// Open the connection
	var err error
	DB, err = sql.Open("postgres", connStr)

	// If connection failed, stop the app and show error
	if err != nil {
		log.Fatal("Could not connect to database:", err)
	}

	// Ping checks if database is actually reachable
	err = DB.Ping()
	if err != nil {
		log.Fatal("Database is not reachable:", err)
	}

	fmt.Println("Connected to database successfully!")
}