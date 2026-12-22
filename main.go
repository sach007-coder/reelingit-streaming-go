package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/handlers"
	"frontendmaster.com/reelingit/logger"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func intializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("movies.log")

	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	return logInstance
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %v", err)
	}

	logInstance := intializeLogger()
	defer logInstance.Close()

	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatal("DATABASE_URL is not set, see .env.example")
	}
	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()
	// sql.Open does not connect, so check the database is reachable before serving.
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	movieHandler := handlers.NewMovieHandler(data.NewMovieRepository(db), logInstance)

	http.HandleFunc("GET /api/movies/top", movieHandler.GetTopMovies)
	http.HandleFunc("GET /api/movies/random", movieHandler.GetRandomMovies)
	http.HandleFunc("GET /api/movies/search", movieHandler.SearchMovies)
	http.HandleFunc("GET /api/movies/{id}", movieHandler.GetMovie)
	http.HandleFunc("GET /api/genres", movieHandler.GetGenres)

	// Page URLs that only exist in the frontend router get index.html, so a refresh works.
	serveIndex := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "public/index.html")
	}
	http.HandleFunc("GET /movies", serveIndex)
	http.HandleFunc("GET /movies/", serveIndex)

	http.Handle("/", http.FileServer(http.Dir("public")))

	fmt.Println("Serving the files on http://localhost:9835")

	const address = "localhost:9835"

	err = http.ListenAndServe(address, nil)

	if err != nil {
		logInstance.Error("server failed", err)
		log.Fatalf("server failed: %v", err)
	}
}
