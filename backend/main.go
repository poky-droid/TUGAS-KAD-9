package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"lab-borrow/backend/routes"
)

// getenv returns the value of an environment variable, or fallback if it is unset.
func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	port := getenv("PORT", "8080")
	frontendDir := getenv("FRONTEND_DIR", "../frontend")

	handler := routes.NewHandler(frontendDir)

	fmt.Printf("LabBorrow API running on http://localhost:%s\n", port)

	log.Fatal(http.ListenAndServe(":"+port, handler))
}
