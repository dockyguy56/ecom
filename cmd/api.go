package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// middleware
	r.Use(middleware.RequestID) // rate limiting
	r.Use(middleware.RealIP)    // rate limiting and Analytics and Tracing
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer) // recover from cash

	r.Use(middleware.Timeout(60 * time.Second)) // timeout

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good"))
	})

	// http.ListenAndServe(":3333", r)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("server has started at addr %s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config config
	// logger
	// dbdriver
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
