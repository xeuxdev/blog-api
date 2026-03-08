package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/xeuxdev/go-blog-api/database"
	"github.com/xeuxdev/go-blog-api/internal/middleware"
	"github.com/xeuxdev/go-blog-api/internal/models"
	"github.com/xeuxdev/go-blog-api/utils"
)

type PostHandler struct {
}

func NewPostHandler() *PostHandler {
	return &PostHandler{}
}

type CreatePostRequest struct {
	Title   string `json:"title"`
	Preview string `json:"preview"`
	Content string `json:"content"`
}

type EditPostRequest struct {
	Title   string `json:"title"`
	Preview string `json:"preview"`
	Content string `json:"content"`
}

// GetPost handles GET requests to fetch a single post by ID.
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	postId := chi.URLParam(r, "id")

	id, err := strconv.Atoi(postId)

	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid post id format", err)
		return
	}

	type PostResponse struct {
		models.Posts
		Author struct {
			ID       int    `json:"id"`
			FullName string `json:"full_name"`
			Email    string `json:"email"`
		} `json:"author"`
	}

	var res PostResponse

	query := `
		SELECT 
			p.id, p.title, p.preview, p.content, p.user_id, p.created_at, p.updated_at,
			u.id, u.full_name, u.email
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = $1
	`

	err = database.DB.QueryRow(r.Context(), query, id).Scan(
		&res.ID,
		&res.Title,
		&res.Preview,
		&res.Content,
		&res.UserID,
		&res.CreatedAt,
		&res.UpdatedAt,
		&res.Author.ID,
		&res.Author.FullName,
		&res.Author.Email,
	)

	if err != nil {

		if err == pgx.ErrNoRows {
			utils.RespondError(w, http.StatusNotFound, "Post Not Found", err)
			return
		}

		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve post", err)
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Post retrieved successfully", res)

}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey)
	if userID == nil {
		utils.RespondError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	uid, ok := userID.(int)

	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, "Invalid user ID type", nil)
		return
	}

	var req CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Preview = strings.TrimSpace(req.Preview)
	req.Content = strings.TrimSpace(req.Content)

	if req.Title == "" || req.Preview == "" || req.Content == "" {
		utils.RespondError(w, http.StatusBadRequest, "Title, preview, and content are required", nil)
		return
	}

	query := `
		INSERT INTO posts (title, preview, content, user_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	var post models.Posts
	post.Title = req.Title
	post.Preview = req.Preview
	post.Content = req.Content
	post.UserID = uid

	err := database.DB.QueryRow(r.Context(), query, req.Title, req.Preview, req.Content, uid).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create post", err)
		return
	}

	utils.RespondSuccess(w, http.StatusCreated, "Post created successfully", post)
}

func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value(middleware.UserIDKey)
	postId := chi.URLParam(r, "id")
	id, err := strconv.Atoi(postId)

	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid post ID format", err)
		return
	}

	if userID == nil {
		utils.RespondError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	uid, ok := userID.(int)

	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, "Invalid user ID type", nil)
		return
	}

	var req EditPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Preview = strings.TrimSpace(req.Preview)
	req.Content = strings.TrimSpace(req.Content)

	if req.Title == "" || req.Preview == "" || req.Content == "" {
		utils.RespondError(w, http.StatusBadRequest, "Title, preview, and content are required", nil)
		return
	}

	query := `
		UPDATE posts
		SET title = $1, preview = $2, content = $3
		WHERE id = $4 AND user_id = $5
		RETURNING id, created_at, updated_at
	`

	var post models.Posts
	post.Title = req.Title
	post.Preview = req.Preview
	post.Content = req.Content
	post.UserID = uid

	err = database.DB.QueryRow(r.Context(), query, req.Title, req.Preview, req.Content, id, uid).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			utils.RespondError(w, http.StatusNotFound, "Post not found or unauthorized", nil)
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update post", err)
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Post updated successfully", post)
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {

	userId := r.Context().Value(middleware.UserIDKey)
	postId := chi.URLParam(r, "id")

	id, err := strconv.Atoi(postId)

	if err != nil {
		utils.RespondError(w, http.StatusUnauthorized, "Invalid post ID format", err)
		return
	}

	if userId == nil {
		utils.RespondError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	uid, ok := userId.(int)

	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, "Invalid user ID type", nil)
		return
	}

	query := `
		DELETE FROM posts
		WHERE id = $1 AND user_id = $2
	`

	commandTag, err := database.DB.Exec(r.Context(), query, id, uid)

	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete post", err)
		return
	}

	if commandTag.RowsAffected() == 0 {
		utils.RespondError(w, http.StatusNotFound, "Post not found or unauthorized", nil)
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Post deleted successfully", nil)
}
