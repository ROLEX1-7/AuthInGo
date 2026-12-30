package router

import (
	"AuthInGo/controller"

	"github.com/go-chi/chi/v5"
)

type Router interface {
	Register(r chi.Router)
}

func SetupRouter(ur Router) *chi.Mux {
	chi_router := chi.NewRouter()

	chi_router.Get("/ping", controller.PingHandler)

	ur.Register(chi_router)

	// log.Println("Hello")

	return chi_router
}
