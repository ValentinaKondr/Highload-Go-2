package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

type UserHandler struct {
	userService        *services.UserService
	integrationService *services.IntegrationService
}

func NewUserHandler(userService *services.UserService, integrationService *services.IntegrationService) *UserHandler {
	return &UserHandler{
		userService:        userService,
		integrationService: integrationService,
	}
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users := h.userService.GetAll()
	writeJSON(w, http.StatusOK, users)
}

// GetUser handles GET /api/users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseUserID(r)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// CreateUser handles POST /api/users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	user, err := decodeUser(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateUser(user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	saved := h.userService.Create(user)

	go utils.LogUserAction("CREATE", saved.ID)
	go utils.SendNotification(saved.ID, "User created successfully")
	h.saveUserToS3(saved)

	writeJSON(w, http.StatusCreated, saved)
}

// UpdateUser handles PUT /api/users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseUserID(r)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := decodeUser(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateUser(user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updated, err := h.userService.Update(id, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	go utils.LogUserAction("UPDATE", updated.ID)
	go utils.SendNotification(updated.ID, "User updated successfully")
	h.saveUserToS3(updated)

	writeJSON(w, http.StatusOK, updated)
}

// DeleteUser handles DELETE /api/users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseUserID(r)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.userService.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	go utils.LogUserAction("DELETE", id)
	go utils.SendNotification(id, "User deleted successfully")

	w.WriteHeader(http.StatusNoContent)
}

func parseUserID(r *http.Request) (int, error) {
	raw := mux.Vars(r)["id"]
	if raw == "" {
		return 0, errors.New("missing id")
	}
	return strconv.Atoi(raw)
}

func decodeUser(r *http.Request) (models.User, error) {
	var u models.User
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&u); err != nil {
		return models.User{}, err
	}
	return u, nil
}

func validateUser(u models.User) error {
	if u.Name == "" || u.Email == "" {
		return errors.New("Name and Email are required")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		utils.HandleError(err, "writeJSON: encoding response")
	}
}

func (h *UserHandler) saveUserToS3(u *models.User) {
	if h.integrationService == nil {
		return
	}
	key := "users/" + strconv.Itoa(u.ID) + ".json"
	h.integrationService.SaveToS3(key, u)
}
