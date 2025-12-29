package handlers

import (
	"encoding/json"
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
	
	// Оптимизация: устанавливаем заголовки один раз
	w.Header().Set("Content-Type", "application/json")
	
	// Оптимизация: используем прямой вызов Encode без дополнительных проверок
	if err := json.NewEncoder(w).Encode(users); err != nil {
		// Ошибка кодирования - логируем асинхронно
		go utils.HandleError(err, "GetAllUsers: encoding response")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// GetUser обрабатывает GET /api/users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		utils.HandleError(err, "GetUser: encoding response")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// CreateUser обрабатывает POST /api/users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Валидация
	if user.Name == "" || user.Email == "" {
		http.Error(w, "Name and Email are required", http.StatusBadRequest)
		return
	}

	// Сохранение пользователя
	savedUser := h.userService.Create(user)

	// Асинхронное логирование
	go utils.LogUserAction("CREATE", savedUser.ID)

	// Асинхронная отправка уведомления
	go utils.SendNotification(savedUser.ID, "User created successfully")

	// Асинхронное сохранение в S3
	if h.integrationService != nil {
		key := "users/" + strconv.Itoa(savedUser.ID) + ".json"
		h.integrationService.SaveToS3(key, savedUser)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(savedUser); err != nil {
		utils.HandleError(err, "CreateUser: encoding response")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// UpdateUser обрабатывает PUT /api/users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Валидация
	if user.Name == "" || user.Email == "" {
		http.Error(w, "Name and Email are required", http.StatusBadRequest)
		return
	}

	updatedUser, err := h.userService.Update(id, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("UPDATE", updatedUser.ID)

	// Асинхронная отправка уведомления
	go utils.SendNotification(updatedUser.ID, "User updated successfully")

	// Асинхронное сохранение в S3
	if h.integrationService != nil {
		key := "users/" + strconv.Itoa(updatedUser.ID) + ".json"
		h.integrationService.SaveToS3(key, updatedUser)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedUser); err != nil {
		utils.HandleError(err, "UpdateUser: encoding response")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DeleteUser обрабатывает DELETE /api/users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.userService.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("DELETE", id)

	// Асинхронная отправка уведомления
	go utils.SendNotification(id, "User deleted successfully")

	w.WriteHeader(http.StatusNoContent)
}

