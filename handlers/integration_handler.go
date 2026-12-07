package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/services"
	"go-microservice/utils"
)

// обработчики, связанные с внешней интеграцией (MinIO/S3)
type IntegrationHandler struct {
	io    *services.IntegrationService
	audit *utils.AuditLogger
	syncFn func(ctx context.Context, id int)
}

//  создаёт обработчик
func NewIntegrationHandler(io *services.IntegrationService, audit *utils.AuditLogger) *IntegrationHandler {
	return &IntegrationHandler{io: io, audit: audit}
}

//  регистрирует маршруты
func (h *IntegrationHandler) Register(r *mux.Router) {
	r.HandleFunc("/api/integration/status", h.Status).Methods(http.MethodGet)
	r.HandleFunc("/api/integration/sync/{id:[0-9]+}", h.SyncUser).Methods(http.MethodPost)
}

//  устанавливает функцию синхронизации пользователя с S3
func (h *IntegrationHandler) SetSyncFn(fn func(ctx context.Context, id int)) {
	h.syncFn = fn
}

// Возвращает состояние интеграции с S3
func (h *IntegrationHandler) Status(w http.ResponseWriter, r *http.Request) {
	if h.io.Enabled() {
		writeJSON(w, http.StatusOK, map[string]string{"minio": "connected"})
		return
	}
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"minio": "degraded"})
}

// Асинхронно перезаписывает снимок пользователя в S3
func (h *IntegrationHandler) SyncUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	go func() {
		h.audit.Log("SYNC_REQUEST", id)
		if h.syncFn != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			h.syncFn(ctx, id)
		}
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "queued", "user_id": strconv.Itoa(id)})
}