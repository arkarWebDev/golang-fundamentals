package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/arkarwebdev/go-fundamentals/internal/api"
	"github.com/arkarwebdev/go-fundamentals/internal/middleware"
	"github.com/arkarwebdev/go-fundamentals/internal/store"
	"github.com/arkarwebdev/go-fundamentals/migrations"
)

type Application struct {
	Logger       *log.Logger
	PostHandler  *api.PostHandler
	UserHandler  *api.UserHandler
	TokenHandler *api.TokenHandler
	Middleware   middleware.UserMiddleware
	DB           *sql.DB
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	postgresDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(postgresDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	postStore := store.NewPostgresPostStore(postgresDB)
	userStore := store.NewPostgresUserStore(postgresDB)
	tokenStore := store.NewPostgresTokenStore(postgresDB)

	postHandler := api.NewPostHandler(postStore, logger)
	userHandler := api.NewUserHandler(userStore, logger)
	tokenHandler := api.NewTokenHandler(tokenStore, userStore, logger)

	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	app := &Application{
		Logger:       logger,
		PostHandler:  postHandler,
		UserHandler:  userHandler,
		TokenHandler: tokenHandler,
		Middleware:   middlewareHandler,
		DB:           postgresDB,
	}

	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is ok\n")
}
