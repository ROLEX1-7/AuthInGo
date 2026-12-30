package services

import (
	db "AuthInGo/db/repositories"
	"fmt"
)

type UserService interface {
	Create() error
}

type UserServiceImp struct {
	user_repo db.UserRepo
}

func (us *UserServiceImp) Create() error {
	fmt.Println("Registering User in service")
	us.user_repo.Create()
	return nil
}

func NewUserService(_user_repo db.UserRepo) UserService {
	fmt.Println(" creating  service")

	return &UserServiceImp{
		user_repo: _user_repo,
	}

}
