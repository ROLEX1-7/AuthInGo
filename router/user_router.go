package router

import (
	"AuthInGo/controller"
	"fmt"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	user_controller *controller.UserController
}

func NewUserRouter(uc *controller.UserController) Router {
	fmt.Println("Inside router")

	return &UserRouter{
		user_controller: uc,
	}
}

func (ur *UserRouter) Register(r chi.Router) {
	r.Post("/signup", ur.user_controller.RegisterUser)
}
