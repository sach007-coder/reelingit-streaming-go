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

	router, err := newRouter(db, []byte(jwtSecret), logInstance)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Serving the files on http://" + address)

	err = http.ListenAndServe(address, router)

	if err != nil {
		logInstance.Error("server failed", err)
		log.Fatalf("server failed: %v", err)
	}
}

func newRouter(db *sql.DB, jwtSecret []byte, logInstance *logger.Logger) (http.Handler, error) {
	mux := http.NewServeMux()

	movieRepo := data.NewMovieRepository(db)
	movieHandler := handlers.NewMovieHandler(movieRepo, logInstance)

	mux.HandleFunc("GET /api/movies/top", movieHandler.GetTopMovies)
	mux.HandleFunc("GET /api/movies/random", movieHandler.GetRandomMovies)
	mux.HandleFunc("GET /api/movies/search", movieHandler.SearchMovies)
	mux.HandleFunc("GET /api/movies/{id}", movieHandler.GetMovie)
	mux.HandleFunc("GET /api/genres", movieHandler.GetGenres)

	accountHandler := handlers.NewAccountHandler(data.NewAccountRepository(db), jwtSecret, logInstance)

	mux.HandleFunc("POST /api/account/register", accountHandler.Register)
	mux.HandleFunc("POST /api/account/authenticate", accountHandler.Authenticate)
	mux.HandleFunc("GET /api/account", accountHandler.RequireLogin(accountHandler.GetAccount))
	mux.HandleFunc("GET /api/account/{collection}", accountHandler.RequireLogin(accountHandler.GetCollection))
	mux.HandleFunc("PUT /api/account/{collection}/{id}", accountHandler.RequireLogin(accountHandler.SaveToCollection))
	mux.HandleFunc("DELETE /api/account/{collection}/{id}", accountHandler.RequireLogin(accountHandler.RemoveFromCollection))

	passkeyRepo, err := data.NewPasskeyRepository(db)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare passkey storage: %w", err)
	}
	passkeyHandler, err := handlers.NewPasskeyHandler(passkeyRepo, accountHandler, "localhost", "http://"+address)
	if err != nil {
		return nil, fmt.Errorf("failed to set up passkeys: %w", err)
	}

	mux.HandleFunc("POST /api/passkey/registration-begin", accountHandler.RequireLogin(passkeyHandler.BeginRegistration))
	mux.HandleFunc("POST /api/passkey/registration-end", accountHandler.RequireLogin(passkeyHandler.EndRegistration))
	mux.HandleFunc("POST /api/passkey/authentication-begin", passkeyHandler.BeginLogin)
	mux.HandleFunc("POST /api/passkey/authentication-end", passkeyHandler.EndLogin)

	pageHandler, err := handlers.NewPageHandler("public/index.html", movieRepo, logInstance)
	if err != nil {
		return nil, fmt.Errorf("failed to load index.html: %w", err)
	}

	mux.HandleFunc("GET /{$}", pageHandler.ServeIndex)
	mux.HandleFunc("GET /movies/{id}", pageHandler.ServeMovie)
	// These URLs only exist in the frontend router, so a refresh needs index.html too.
	mux.HandleFunc("GET /movies", pageHandler.ServeIndex)
	mux.HandleFunc("GET /account", pageHandler.ServeIndex)
	mux.HandleFunc("GET /account/", pageHandler.ServeIndex)

	mux.Handle("/", http.FileServer(http.Dir("public")))

	return mux, nil
}
