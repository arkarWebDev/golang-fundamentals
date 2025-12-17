package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/arkarwebdev/go-fundamentals/internal/api"
	"github.com/arkarwebdev/go-fundamentals/internal/store"
	"github.com/arkarwebdev/go-fundamentals/migrations"
)

type Application struct {
	Logger      *log.Logger
	PostHandler *api.PostHandler
	DB          *sql.DB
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
	postHandler := api.NewPostHandler(postStore, logger)

	app := &Application{
		Logger:      logger,
		PostHandler: postHandler,
		DB:          postgresDB,
	}

	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is ok\n")
}
