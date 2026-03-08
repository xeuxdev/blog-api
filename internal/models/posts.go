package models

import "time"

type Posts struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Preview   string    `json:"preview"`
	Content   string    `json:"content"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
