package main

import (
	"log"
	"net/http"
	"ticket-system/database"
	"ticket-system/handlers"
	"ticket-system/middleware"
)

func main() {
	// Initialize database
	database.InitDB("ticket-system.db")

	// Create a new ServeMux for routing
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("POST /auth/register", handlers.RegisterHandler)
	mux.HandleFunc("POST /auth/login", handlers.LoginHandler)

	// Protected routes (we create a sub-mux or just wrap the handlers)
	// Go 1.22 routing handles methods and paths nicely
	mux.Handle("POST /tickets", middleware.AuthMiddleware(http.HandlerFunc(handlers.CreateTicketHandler)))
	mux.Handle("GET /tickets", middleware.AuthMiddleware(http.HandlerFunc(handlers.ListTicketsHandler)))
	mux.Handle("GET /tickets/{id}", middleware.AuthMiddleware(http.HandlerFunc(handlers.GetTicketHandler)))
	mux.Handle("PATCH /tickets/{id}/status", middleware.AuthMiddleware(http.HandlerFunc(handlers.UpdateTicketStatusHandler)))

	log.Println("Server starting on port 8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
