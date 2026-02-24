package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/arkarwebdev/go-fundamentals/internal/app"
	"github.com/arkarwebdev/go-fundamentals/internal/routes"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Note: No .env file found. Relying on system environment variables.")
	}

	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}
	app.Logger.Println("Our app is live.")

	var port int

	flag.IntVar(&port, "port", 8080, "Use to change server port.")
	flag.Parse()

	r := routes.SetupRoutes(app)

	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	app.Logger.Printf("Server is running on port %d\n", port)

	err = s.ListenAndServe()
	if err != nil {
		app.Logger.Fatal(err)
	}
}
