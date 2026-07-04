package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"ticket-system/database"
	"ticket-system/middleware"
	"ticket-system/models"
)

func CreateTicketHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	var req models.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	stmt, err := database.DB.Prepare("INSERT INTO tickets (user_id, title, status) VALUES (?, ?, 'open')")
	if err != nil {
		http.Error(w, "Failed to prepare statement", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	res, err := stmt.Exec(userID, req.Title)
	if err != nil {
		http.Error(w, "Failed to create ticket", http.StatusInternalServerError)
		return
	}

	ticketID, _ := res.LastInsertId()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      ticketID,
		"message": "Ticket created successfully",
	})
}

func ListTicketsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	rows, err := database.DB.Query("SELECT id, user_id, title, status, created_at, updated_at FROM tickets WHERE user_id = ?", userID)
	if err != nil {
		http.Error(w, "Failed to query tickets", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			http.Error(w, "Failed to parse tickets", http.StatusInternalServerError)
			return
		}
		tickets = append(tickets, t)
	}

	if tickets == nil {
		tickets = []models.Ticket{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tickets)
}

func GetTicketHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)
	ticketIDStr := r.PathValue("id")
	ticketID, err := strconv.Atoi(ticketIDStr)
	if err != nil {
		http.Error(w, "Invalid ticket ID", http.StatusBadRequest)
		return
	}

	var t models.Ticket
	row := database.DB.QueryRow("SELECT id, user_id, title, status, created_at, updated_at FROM tickets WHERE id = ? AND user_id = ?", ticketID, userID)
	err = row.Scan(&t.ID, &t.UserID, &t.Title, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Ticket not found or unauthorized", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func UpdateTicketStatusHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)
	ticketIDStr := r.PathValue("id")
	ticketID, err := strconv.Atoi(ticketIDStr)
	if err != nil {
		http.Error(w, "Invalid ticket ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateTicketStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Status != "open" && req.Status != "in_progress" && req.Status != "closed" {
		http.Error(w, "Invalid status. Must be open, in_progress, or closed", http.StatusBadRequest)
		return
	}

	// Fetch current status
	var currentStatus string
	row := database.DB.QueryRow("SELECT status FROM tickets WHERE id = ? AND user_id = ?", ticketID, userID)
	err = row.Scan(&currentStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Ticket not found or unauthorized", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Rule: closed -> cannot move back to open or in_progress
	if currentStatus == "closed" {
		http.Error(w, "Cannot update a closed ticket", http.StatusBadRequest)
		return
	}

	// Rule: open -> in_progress -> closed is ideal, but as long as it's not closed, we can change it to valid statuses
	stmt, err := database.DB.Prepare("UPDATE tickets SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?")
	if err != nil {
		http.Error(w, "Failed to prepare statement", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	_, err = stmt.Exec(req.Status, ticketID, userID)
	if err != nil {
		http.Error(w, "Failed to update ticket", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Ticket status updated successfully"})
}
