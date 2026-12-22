// Loads the movie data into an empty database. Run from the project root:
//
//	go run ./import
package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %v", err)
	}
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatal("Failed to open database: ", err)
	}
	defer db.Close()

	sqlContent, err := os.ReadFile("import/database-dump.sql")
	if err != nil {
		log.Fatal("Failed to read SQL file: ", err)
	}

	// Postgres runs a multi-statement Exec as one transaction, so a failure leaves nothing half imported.
	if _, err := db.Exec(string(sqlContent)); err != nil {
		log.Fatal("Import failed, nothing was changed: ", err)
	}

	var movies int
	if err := db.QueryRow("SELECT COUNT(*) FROM movies").Scan(&movies); err != nil {
		log.Fatal("Failed to count movies: ", err)
	}
	log.Printf("Import complete: %d movies", movies)
}
