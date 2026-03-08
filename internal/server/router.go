package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
	"github.com/xeuxdev/go-blog-api/internal/handler"
	appMiddleware "github.com/xeuxdev/go-blog-api/internal/middleware"
	"go.uber.org/zap"
)

func New(rateLimiter *appMiddleware.RateLimiter, allowedOrigins []string, log *zap.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.StripSlashes)
	r.Use(appMiddleware.Recoverer(log))
	r.Use(appMiddleware.Logger(log))

	// CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id", "X-CSRF-Token"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: false,
		MaxAge:           300,
	})

	r.Use(c.Handler)

	userHandler := handler.NewUserHandler()
	authHandler := handler.NewAuthHandler()
	postHandler := handler.NewPostHandler()

	r.Get("/health", handler.Health)

	r.Group(func(r chi.Router) {
		r.Use(rateLimiter.Handler)

		r.Route("/api/v1", func(r chi.Router) {
			r.Route("/auth", func(r chi.Router) {
				r.Post("/register", authHandler.Register)
				r.Post("/login", authHandler.Login)
			})
			r.Route("/user", func(r chi.Router) {
				r.Get("/{id}", userHandler.GetUser)
			})
			r.Route("/post", func(r chi.Router) {
				r.Get("/{id}", postHandler.GetPost)
				r.With(appMiddleware.Auth).Post("/", postHandler.CreatePost)
				r.With(appMiddleware.Auth).Put("/{id}", postHandler.UpdatePost)
				r.With(appMiddleware.Auth).Delete("/{id}", postHandler.DeletePost)
			})
		})

	})

	return r
}
