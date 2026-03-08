package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/xeuxdev/go-blog-api/config"
	handler "github.com/xeuxdev/go-blog-api/utils"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			handler.RespondError(w, http.StatusUnauthorized, "Missing authorization header", nil)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			handler.RespondError(w, http.StatusUnauthorized, "Invalid authorization header format", nil)
			return
		}

		tokenString := parts[1]
		secret := config.GetConfig().JWTSecret

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			handler.RespondError(w, http.StatusUnauthorized, "Invalid token", err)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			handler.RespondError(w, http.StatusUnauthorized, "Invalid token claims", nil)
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			handler.RespondError(w, http.StatusUnauthorized, "Invalid user id in token", nil)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, int(userIDFloat))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
