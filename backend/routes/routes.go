package routes

import (
	"net/http"

	"lab-borrow/backend/controllers"
)

func NewAPIHandler() http.Handler {
	mux := http.NewServeMux()

	// Equipment Routes
	mux.HandleFunc("/api/equipment", controllers.EquipmentHandler)
	mux.HandleFunc("/api/equipment/", controllers.EquipmentHandler)

	// Borrower Routes
	mux.HandleFunc("/api/borrowers", controllers.BorrowerHandler)
	mux.HandleFunc("/api/borrowers/", controllers.BorrowerHandler)

	// Borrowing Routes
	mux.HandleFunc("/api/borrowings", controllers.BorrowingHandler)
	mux.HandleFunc("/api/borrowings/", controllers.BorrowingHandler)

	// Summary Routes
	mux.HandleFunc("/api/dashboard", controllers.DashboardHandler)
	mux.HandleFunc("/api/availability", controllers.AvailabilityHandler)

	// Authentication Routes
	mux.HandleFunc("/api/auth/register", controllers.RegisterHandler)
	mux.HandleFunc("/api/auth/login", controllers.LoginHandler)

	return mux
}

func NewHandler(frontendDir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(frontendDir)))
	mux.Handle("/api/", NewAPIHandler())
	return mux
}
