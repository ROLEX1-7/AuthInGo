package main

import (
	"AuthInGo/app"
	"AuthInGo/config/env"
	"fmt"
	"net/http"
	// "github.com/joho/godotenv"
	// "os"
	// "log"
)

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Println("hello api ")
}

func main() {

	// http.HandleFunc("/hello" , hello);
	// fmt.Println("Server listening on http://localhost:8090")

	// http.ListenAndServe(":8090", nil);

	//    PORT := os.Getenv();
	config.Load()

	cfg := app.NewConfig()

	app := app.NewApplication(cfg)

	app.Run()

}
