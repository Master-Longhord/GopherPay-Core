package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Master-Longhord/gopherpay/internal/api"
	"github.com/Master-Longhord/gopherpay/internal/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
)

const (
	dbDriver = "postgres"
	dbSource = "postgresql://root:secret@127.0.0.1:5432/gopherpay?sslmode=disable"
)

func main() {
	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("Cannot connect to db:", err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(25)
	conn.SetConnMaxLifetime(5 * time.Minute)

	store := db.NewStore(conn)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// --- 1. PUBLIC ROUTES (No Token Needed) ---
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("GopherPay API: Systems Online 🚀"))
	})

	r.Post("/users", api.CreateUser(store))      // Signup
	r.Post("/users/login", api.LoginUser(store)) // Login
	r.Post("/tokens/renew_access", api.RenewAccessToken(store))

	// --- 2. PROTECTED ROUTES (Token Required) ---
	r.Group(func(r chi.Router) {
		r.Use(api.AuthMiddleware)

		r.Route("/accounts", func(r chi.Router) {
			r.Post("/", api.CreateAccount(store))
			r.Get("/{id}", api.GetAccount(store))
			r.Post("/{id}/deposit", api.DepositMoney(store))
		})

		r.Post("/transfers", api.CreateTransfer(store))
	})
	// --- START SERVER ---
	fmt.Println("GopherPay API is running on :8080")
	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal("Cannot start server:", err)
	}
}
