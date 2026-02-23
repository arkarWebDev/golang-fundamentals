package routes

import (
	"github.com/arkarwebdev/go-fundamentals/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(app.Middleware.Authenticate)

		r.Get("/posts/{id}", app.Middleware.RequireUser(app.PostHandler.HandleGetPostById))
		r.Post("/posts", app.Middleware.RequireUser(app.PostHandler.HandleCreatePost))
		r.Put("/posts/{id}", app.Middleware.RequireUser(app.PostHandler.HandleUpdatePost))
		r.Delete("/posts/{id}", app.Middleware.RequireUser(app.PostHandler.HandleDeletePost))
	})

	r.Get("/health", app.HealthCheck)

	r.Get("/posts", app.PostHandler.HandleGetPosts)

	r.Post("/register", app.UserHandler.HandleRegister)
	r.Post("/auth/token", app.TokenHandler.HandleTokenCreate)
	return r
}
