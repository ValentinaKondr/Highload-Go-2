package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"go-microservice/services"
	"go-microservice/utils"
)

type IntegrationHandler struct {
	integrationService *services.IntegrationService
}

func NewIntegrationHandler(integrationService *services.IntegrationService) *IntegrationHandler {
	return &IntegrationHandler{
		integrationService: integrationService,
	}
}

func (h *IntegrationHandler) GetFromS3(w http.ResponseWriter, r *http.Request) {
	if h.integrationService == nil {
		http.Error(w, "Integration service not available", http.StatusServiceUnavailable)
		return
	}

	vars := mux.Vars(r)
	key := vars["key"]

	data, err := h.integrationService.GetFromS3(key)
	if err != nil {
		utils.HandleError(err, "GetFromS3: retrieving data")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// HealthCheck обрабатывает GET /health
func (h *IntegrationHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":  "ok",
		"service": "go-microservice",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

