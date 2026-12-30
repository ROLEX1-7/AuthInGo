package app

import (
	config "AuthInGo/config/env"
	"AuthInGo/controller"
	db "AuthInGo/db/repositories"
	"AuthInGo/router"
	"AuthInGo/services"
	"fmt"
	"net/http"
	"time"
)

type Config struct {
	Addr string // port
}

type Application struct {
	Config Config
	Store  *db.Storage
}

// config constructor
func NewConfig() Config {
	port := config.Getstring("PORT", ":8091")
	return Config{
		Addr: port,
	}
}

// application constructor
func NewApplication(config Config) Application {
	return Application{
		Config: config,
		Store:  db.NewStorage(),
	}
}

func (app *Application) Run() error {

	urepo := db.NewUserRepo()

	us := services.NewUserService(urepo)
	uc := controller.NewUserController(us)
	ur := router.NewUserRouter(uc)

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      router.SetupRouter(ur),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	fmt.Println("Using port number printer", app.Config.Addr)

	return server.ListenAndServe()
}
