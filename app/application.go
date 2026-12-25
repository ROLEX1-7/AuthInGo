package app

import(
	"fmt"
	"net/http"
	"time"
)


type Config struct{
	Addr string // port
}

type Application struct{
	Config Config
}

// config constructor
func NewConfig(addr string) Config{
	return Config{
		Addr: addr,
	}
}

// application constructor
func NewApplication(config Config) Application{
	return Application{
		Config: config,
	}
}

func (app *Application) Run() error{

	server := &http.Server{
		Addr: app.Config.Addr,
		Handler: nil,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second, 
	}

	fmt.Println("Using port number printer" , app.Config.Addr);

	return server.ListenAndServe();
}