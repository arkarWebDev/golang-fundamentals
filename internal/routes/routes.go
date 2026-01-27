package routes

import (
	"github.com/arkarwebdev/go-fundamentals/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", app.HealthCheck)
	r.Get("/posts/{id}", app.PostHandler.HandleGetPostById)
	r.Post("/posts", app.PostHandler.HandleCreatePost)
	r.Get("/posts", app.PostHandler.HandleGetPosts)
	r.Put("/posts/{id}", app.PostHandler.HandleUpdatePost)
	r.Delete("/posts/{id}", app.PostHandler.HandleDeletePost)

	r.Post("/register", app.UserHandler.HandleRegister)
	r.Post("/auth/token", app.TokenHandler.HandleTokenCreate)
	return r
}
