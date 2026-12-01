package main

import (
	"log"
	"net/http"
	"user-api/internal/handlers"
	"user-api/internal/user"
)

type apiConfig struct {
	u handlers.UserHandler
}

func main() {

	api := apiConfig{u: handlers.UserHandler{UserService: user.GetUserSerivce()}}

	http.HandleFunc("GET /users", api.u.GetAllUsers)
	http.HandleFunc("POST /users", api.u.CreateUser)
	http.HandleFunc("GET /users/{id}", api.u.GetUser)
	http.HandleFunc("DELETE /users/{id}", api.u.DeleteUser)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Error while starting the server %v", err)
	}
}
