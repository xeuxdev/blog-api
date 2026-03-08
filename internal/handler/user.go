package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/xeuxdev/go-blog-api/database"
	"github.com/xeuxdev/go-blog-api/internal/models"
	"github.com/xeuxdev/go-blog-api/utils"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// GetUser handles GET requests to fetch a single user by ID.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Parse the user ID from the URL (e.g. /users/{id})
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	var user models.Users

	// Query the database for the user
	query := `
		SELECT id, email, full_name, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	err = database.DB.QueryRow(context.Background(), query, id).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		// Differentiate between "not found" vs a database failure
		if err == pgx.ErrNoRows {
			utils.RespondError(w, http.StatusNotFound, "User not found", nil)
			return
		}

		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "User retrieved successfully", user)
}
