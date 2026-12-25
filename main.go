package main

import("fmt"
	"net/http"
"AuthInGo/app")
	


func hello(w http.ResponseWriter , req *http.Request){
	fmt.Println("hello api ");
}

func main(){

	// http.HandleFunc("/hello" , hello);
	// fmt.Println("Server listening on http://localhost:8090")

	// http.ListenAndServe(":8090", nil);

	cfg := app.NewConfig(":8090");

	app := app.NewApplication(cfg);

	app.Run();

}