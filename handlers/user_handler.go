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

// UserHandler — HTTP-обработчики CRUD для пользователей
type UserHandler struct {
	svc  *services.UserService
	audit *utils.AuditLogger
}

// создание обработчиа
func NewUserHandler(svc *services.UserService, audit *utils.AuditLogger) *UserHandler {
	return &UserHandler{svc: svc, audit: audit}
}

//  регистрирует маршруты на mux.Router
func (h *UserHandler) Register(r *mux.Router) {
	r.HandleFunc("/api/users", h.ListUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users", h.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id:[0-9]+}", h.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id:[0-9]+}", h.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id:[0-9]+}", h.DeleteUser).Methods(http.MethodDelete)
}

//   GET /api/users
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users := h.svc.List()
	writeJSON(w, http.StatusOK, users)
}

//  GET /api/users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	user, found := h.svc.Get(id)
	if !found {
		h.audit.LogError("GET", id, models.ErrNotFound)
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

//  POST /api/users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	savedUser, err := h.svc.Create(user)
	if err != nil {
		h.audit.LogError("CREATE", 0, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Асинхронное логирование — после присвоения ID, чтобы избежать ID=0
	go h.audit.Log("CREATE", savedUser.ID)

	writeJSON(w, http.StatusCreated, savedUser)
}

//  PUT /api/users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	updated, err := h.svc.Update(id, user)
	if err != nil {
		h.audit.LogError("UPDATE", id, err)
		if err == models.ErrNotFound {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	go h.audit.Log("UPDATE", id)
	writeJSON(w, http.StatusOK, updated)
}

//  DELETE /api/users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(id); err != nil {
		h.audit.LogError("DELETE", id, err)
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	go h.audit.Log("DELETE", id)
	w.WriteHeader(http.StatusNoContent)
}

// --- helpers ---

func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":` + jsonString(msg) + `}`))
}

// jsonString кодирует строку в JSON-строку без сторонних зависимостей.
func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}