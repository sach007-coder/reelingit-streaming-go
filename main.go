package main

import (
	"fmt"
	"log"
	"net/http"

	"frontendmaster.com/reelingit/handlers"
	"frontendmaster.com/reelingit/logger"
)

func intializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("movies.log")

	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	return logInstance
}

func main() {
	logInstance := intializeLogger()
	defer logInstance.Close()

	movieHandler := &handlers.MovieHandler{
		logger: logInstance,
	}

	http.HandleFunc("/api/movies/top", movieHandler.GetTopMovies)

	http.Handle("/", http.FileServer(http.Dir("public")))

	fmt.Println("Serving the files on http://localhost:9835")

	const address = "localhost:9835"

	err := http.ListenAndServe(address, nil)

	if err != nil {
		logInstance.Error("server failed", err)
		log.Fatalf("server failed: %v", err)
	}
}
