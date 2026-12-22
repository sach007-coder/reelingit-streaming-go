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

const address = "localhost:9835"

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
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must have at least 32 characters, see .env.example")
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

	movieRepo := data.NewMovieRepository(db)
	movieHandler := handlers.NewMovieHandler(movieRepo, logInstance)

	http.HandleFunc("GET /api/movies/top", movieHandler.GetTopMovies)
	http.HandleFunc("GET /api/movies/random", movieHandler.GetRandomMovies)
	http.HandleFunc("GET /api/movies/search", movieHandler.SearchMovies)
	http.HandleFunc("GET /api/movies/{id}", movieHandler.GetMovie)
	http.HandleFunc("GET /api/genres", movieHandler.GetGenres)

	accountHandler := handlers.NewAccountHandler(data.NewAccountRepository(db), []byte(jwtSecret), logInstance)

	http.HandleFunc("POST /api/account/register", accountHandler.Register)
	http.HandleFunc("POST /api/account/authenticate", accountHandler.Authenticate)
	http.HandleFunc("GET /api/account", accountHandler.RequireLogin(accountHandler.GetAccount))
	http.HandleFunc("GET /api/account/{collection}", accountHandler.RequireLogin(accountHandler.GetCollection))
	http.HandleFunc("PUT /api/account/{collection}/{id}", accountHandler.RequireLogin(accountHandler.SaveToCollection))
	http.HandleFunc("DELETE /api/account/{collection}/{id}", accountHandler.RequireLogin(accountHandler.RemoveFromCollection))

	passkeyRepo, err := data.NewPasskeyRepository(db)
	if err != nil {
		log.Fatalf("failed to prepare passkey storage: %v", err)
	}
	passkeyHandler, err := handlers.NewPasskeyHandler(passkeyRepo, accountHandler, "localhost", "http://"+address)
	if err != nil {
		log.Fatalf("failed to set up passkeys: %v", err)
	}

	http.HandleFunc("POST /api/passkey/registration-begin", accountHandler.RequireLogin(passkeyHandler.BeginRegistration))
	http.HandleFunc("POST /api/passkey/registration-end", accountHandler.RequireLogin(passkeyHandler.EndRegistration))
	http.HandleFunc("POST /api/passkey/authentication-begin", passkeyHandler.BeginLogin)
	http.HandleFunc("POST /api/passkey/authentication-end", passkeyHandler.EndLogin)

	pageHandler, err := handlers.NewPageHandler("public/index.html", movieRepo, logInstance)
	if err != nil {
		log.Fatalf("failed to load index.html: %v", err)
	}

	http.HandleFunc("GET /{$}", pageHandler.ServeIndex)
	http.HandleFunc("GET /movies/{id}", pageHandler.ServeMovie)
	// These URLs only exist in the frontend router, so a refresh needs index.html too.
	http.HandleFunc("GET /movies", pageHandler.ServeIndex)
	http.HandleFunc("GET /account", pageHandler.ServeIndex)
	http.HandleFunc("GET /account/", pageHandler.ServeIndex)

	http.Handle("/", http.FileServer(http.Dir("public")))

	fmt.Println("Serving the files on http://" + address)

	err = http.ListenAndServe(address, nil)

	if err != nil {
		logInstance.Error("server failed", err)
		log.Fatalf("server failed: %v", err)
	}
}
