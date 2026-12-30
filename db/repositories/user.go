package db

import (
	// "database/sql"
	"fmt"
)

type UserRepo interface {
	Create() error
}

type UserRepoImp struct {
	// db *sql.DB
}

func NewUserRepo() UserRepo {

	fmt.Println("Creating repo")
	return &UserRepoImp{
		// db: db,
	}
}

func (u *UserRepoImp) Create() error {
	fmt.Println("registering user in repo")
	return nil
}
