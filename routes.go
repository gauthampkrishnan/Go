package main

import (
	"net/http"
	"webApp/config"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func routes(app *config.AppConfig) http.Handler {
	// mux := pat.New()

	// mux.Get("/", http.HandlerFunc(Repo.Home))
	// mux.Get("/About", http.HandlerFunc(Repo.About))

	mux := chi.NewRouter()
	mux.Use(middleware.Recoverer)
	mux.Use(middleware.Logger)
	mux.Use(NoSurv)
	mux.Use(SessionLoad)
	mux.Get("/Home", Repo.Home)
	mux.Get("/About", Repo.About)
	return mux
}
