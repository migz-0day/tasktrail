package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/database"
	"github.com/migz-0day/tasktrail/backend/internal/middleware"
)

type ProjectHandler struct {
	DB *pgxpool.Pool
}
type CreateProjectReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateProjectReq

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		http.Error(w, "project name is required", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	project, err := database.CreateProject(
		r.Context(),
		h.DB,
		database.CreateProjInput{
			UserID:      userID,
			Name:        input.Name,
			Description: input.Description,
		},
	)
	if err != nil {
		log.Printf("create project %v", err)
		http.Error(w, "could not create project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(project)
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	projects, err := database.GetProjects(r.Context(), h.DB, userID)
	if err != nil {
		log.Printf("get projects %v", err)
		http.Error(w, "could not retrieve projects", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(projects)
}
