package main

import (
	"fmt"
	"log"
	"net/http"

	"lab-borrow/backend/routes"
)

func main() {
	handler := routes.NewHandler("../frontend")

	fmt.Println("LabBorrow API running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", handler))
}
