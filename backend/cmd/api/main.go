package main

import (
	"encoding/json"
	"log"
	"net/http"

	//"golang.org/x/text/message"
)

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health",healthHandler)

	server := &http.Server{
		Addr: ":8081",
		Handler: mux,
	}
	log.Println("Tasktrail server running on http://localhost:8081")

	err := server.ListenAndServe()
	if err != nil{
		log.Fatal("server failed",err)
	}
}

func healthHandler(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")

	response := map[string]string{
		"status":"ok",
		"message":"tasktail api is running",
	}

	json.NewEncoder(w).Encode(response)
}

