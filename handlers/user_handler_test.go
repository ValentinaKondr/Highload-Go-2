package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
)

func newTestRouter() (*mux.Router, *services.UserService) {
	us := services.NewUserService()
	h := NewUserHandler(us, nil)

	r := mux.NewRouter()
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", h.GetAllUsers).Methods(http.MethodGet)
	api.HandleFunc("/users/{id}", h.GetUser).Methods(http.MethodGet)
	api.HandleFunc("/users", h.CreateUser).Methods(http.MethodPost)
	api.HandleFunc("/users/{id}", h.UpdateUser).Methods(http.MethodPut)
	api.HandleFunc("/users/{id}", h.DeleteUser).Methods(http.MethodDelete)

	return r, us
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	return rr
}

func TestUsers_Create_Get_List_Delete(t *testing.T) {
	router, _ := newTestRouter()

	// Create
	rr := doJSON(t, router, http.MethodPost, "/api/users", models.User{
		Name:  "Alice",
		Email: "alice@example.com",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rr.Code, rr.Body.String())
	}

	var created models.User
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil {
		t.Fatalf("decode create resp: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero id")
	}

	// Get by id
	rr = doJSON(t, router, http.MethodGet, "/api/users/"+itoa(created.ID), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", rr.Code, rr.Body.String())
	}

	// List
	rr = doJSON(t, router, http.MethodGet, "/api/users", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rr.Code, rr.Body.String())
	}
	var list []models.User
	if err := json.NewDecoder(rr.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 user, got %d", len(list))
	}

	// Delete
	rr = doJSON(t, router, http.MethodDelete, "/api/users/"+itoa(created.ID), nil)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", rr.Code, rr.Body.String())
	}

	// Get after delete -> 404
	rr = doJSON(t, router, http.MethodGet, "/api/users/"+itoa(created.ID), nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestUsers_Create_Validation(t *testing.T) {
	router, _ := newTestRouter()

	rr := doJSON(t, router, http.MethodPost, "/api/users", models.User{Name: "", Email: ""})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestUsers_Get_InvalidID(t *testing.T) {
	router, _ := newTestRouter()

	rr := doJSON(t, router, http.MethodGet, "/api/users/not-a-number", nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
}

// tiny helper to avoid fmt in tests
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return sign + string(b[i:])
}
