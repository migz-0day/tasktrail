package handlers

import (
	"encoding/json"
	"net/http"
	"log"

	//"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/database"
)

type UserHandler struct{
	DB *pgxpool.Pool
}

func (h *UserHandler)GetUsers(w http.ResponseWriter,r *http.Request){
	users,err := database.GetUsers(r.Context(),h.DB)
	if err != nil{
		log.Printf("getusers database error %v",err)
		http.Error(w,"failed to retrieve users",http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type","application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil{
		return
	}
}

