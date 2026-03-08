package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xeuxdev/go-blog-api/config"
	"github.com/xeuxdev/go-blog-api/database"
	"github.com/xeuxdev/go-blog-api/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

type RegisterRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.FullName == "" || req.Password == "" {
		utils.RespondError(w, http.StatusBadRequest, "All fields are required", nil)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}

	query := `
		INSERT INTO users (email, full_name, password)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time
	err = database.DB.QueryRow(context.Background(), query, req.Email, req.FullName, string(hashedPassword)).
		Scan(&id, &createdAt, &updatedAt)

	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			utils.RespondError(w, http.StatusConflict, "Email already exists", nil)
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	utils.RespondSuccess(w, http.StatusCreated, "User registered successfully", map[string]any{
		"id":         id,
		"email":      req.Email,
		"full_name":  req.FullName,
		"created_at": createdAt,
		"updated_at": updatedAt,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	var id int
	var passwordHash, fullName string

	if req.Email == "" || req.Password == "" {
		utils.RespondError(w, http.StatusBadRequest, "All fields are required", nil)
		return
	}

	query := `
		SELECT id, password, full_name
		FROM users
		WHERE email = $1
	`
	err := database.DB.QueryRow(context.Background(), query, req.Email).Scan(&id, &passwordHash, &fullName)
	if err != nil {
		if err == pgx.ErrNoRows {
			utils.RespondError(w, http.StatusUnauthorized, "Invalid email or password", nil)
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Database error", err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		utils.RespondError(w, http.StatusUnauthorized, "Invalid email or password", nil)
		return
	}

	secret := config.GetConfig().JWTSecret

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"email":   req.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to generate token", err)
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Login successful", map[string]any{
		"token": tokenString,
		"user": map[string]any{
			"id":        id,
			"email":     req.Email,
			"full_name": fullName,
		},
	})
}
