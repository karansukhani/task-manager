package main

import (
	"log"
	"net/http"
	"os"
	"task-manager/config"
	"task-manager/routes"
)

func main() {
	config.InitDB()
	r := routes.SetupRoutes()

	port := os.Getenv("PORT")

	log.Printf("Server starting on port:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
