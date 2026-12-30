package db

type Storage struct { // takes care of Dependency Injection
	user_Repo UserRepo
}

func NewStorage() *Storage {
	return &Storage{
		user_Repo: &UserRepoImp{},
	}
}
