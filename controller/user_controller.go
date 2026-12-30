package controller

import (
	"AuthInGo/services"
	"fmt"
	"net/http"
)

type UserController struct {
	user_service services.UserService
}

func NewUserController(us services.UserService) *UserController {
	fmt.Println("Creating controller")

	return &UserController{
		user_service: us,
	}
}

func (uc *UserController) RegisterUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Registering user in controller")
	uc.user_service.Create()
	w.Write([]byte("Registering user in controller"))

}
