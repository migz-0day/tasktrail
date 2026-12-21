package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/migz-0day/tasktrail/backend/internal/config"
	"github.com/migz-0day/tasktrail/backend/internal/database"
	"github.com/migz-0day/tasktrail/backend/internal/handlers"
	"github.com/migz-0day/tasktrail/backend/internal/middleware"
	//"golang.org/x/text/message"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("configuration error ", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database error ", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"status":   "ok",
			"database": "connected",
		})
	})

	UserHandler := &handlers.UserHandler{DB: db}
	mux.HandleFunc("GET /api/users", UserHandler.GetUsers)

	mux.HandleFunc("POST /api/users", UserHandler.CreateUser)

	mux.HandleFunc("POST /api/login", UserHandler.Login)

	mux.Handle("GET /api/me", middleware.RequireAuth(db)(http.HandlerFunc(UserHandler.Me)))

	mux.HandleFunc("POST /api/logout", UserHandler.Logout)

	projectHandler := &handlers.ProjectHandler{DB: db}
	mux.Handle("POST /api/projects", middleware.RequireAuth(db)(http.HandlerFunc(projectHandler.Create)))

	mux.Handle("GET /api/projects", middleware.RequireAuth(db)(http.HandlerFunc(projectHandler.List)))

	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: mux,
	}
	//prt := server.Addr

	log.Println("Tasktrail server running on port", cfg.ServerPort)
	log.Fatal(server.ListenAndServe())

}
