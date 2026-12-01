package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"user-api/internal/user"
)

type UserHandler struct {
	UserService user.UserService
}

func (uHandler UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	// need an instance of userService in this pacakge
	users := uHandler.UserService.GetAllUsers()
	respondWithJson(w, http.StatusOK, users)
}

func (uHandler UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	data := user.CreateUserRequest{}
	err := decoder.Decode(&data)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error while decoding body", err)
		return
	}

	userName := strings.TrimSpace(data.Name)
	if userName == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid username", nil)
		return
	}

	newUser := uHandler.UserService.CreateUser(userName)

	respondWithJson(w, http.StatusCreated, newUser)
}

func (uHandler UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}
	if id < 1 {
		respondWithError(w, http.StatusBadRequest, "ID must be a positive value", nil)
		return
	}

	user, found := uHandler.UserService.GetUser(id)

	if !found {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}

	respondWithJson(w, http.StatusOK, user)
}

func (uHandler UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}
	if id < 1 {
		respondWithError(w, http.StatusBadRequest, "ID must be a positive value", nil)
		return
	}

	success := uHandler.UserService.DeleteUser(id)

	if !success {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
