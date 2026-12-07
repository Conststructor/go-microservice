package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// --- Конфигурация ---
	addr := ":" + getenv("PORT", "8080")
	auditWorkers := 4
	notifyWorkers := 2

	// --- Инициализация компонентов ---
	audit := utils.NewAuditLogger(auditWorkers, 16384)

	notifySend, notifyStop := utils.StartNotifications(notifyWorkers)

	// Audit-логирование: асинхронный канал (не блокирует обработчик).
	onAudit := func(action string, userID int) { audit.Log(action, userID) }

	userSvc := services.NewUserService(onAudit)

	integrationSvc := services.NewIntegrationService(services.IntegrationConfig{
		Endpoint:  getenv("MINIO_ENDPOINT", "localhost:9000"),
		AccessKey: getenv("MINIO_ACCESS_KEY", "minioadmin"),
		SecretKey: getenv("MINIO_SECRET_KEY", "minioadmin"),
		Bucket:    getenv("MINIO_BUCKET", "users"),
	}, notifySend)

	// --- HTTP-роутер (gorilla/mux) ---
	r := mux.NewRouter()

	// CRUD-обработчики.
	userHandler := handlers.NewUserHandler(userSvc, audit)
	userHandler.Register(r)

	// Интеграционные обработчики (MinIO/S3).
	integrationHandler := handlers.NewIntegrationHandler(integrationSvc, audit)
	// Функция синхронизации: берём пользователя из сервиса и кладём в S3.
	integrationHandler.SetSyncFn(func(ctx context.Context, id int) {
		if u, ok := userSvc.Get(id); ok {
			integrationSvc.SaveUser(ctx, u)
		}
	})
	integrationHandler.Register(r)

	// Служебные эндпоинты.
	r.Handle("/metrics", metrics.MetricsHandler()).Methods(http.MethodGet)
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeSimple(w, http.StatusOK, "ok")
	}).Methods(http.MethodGet)

	// Порядок middleware: metrics -> rate limit -> роутер.
	handler := metrics.MetricsMiddleware(utils.RateLimitMiddleware(r))

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// --- Graceful shutdown ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		limit, burst := utils.LimiterStats()
		log.Printf("Starting server on %s | rate limit: %.0f req/s, burst %d", addr, limit, burst)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-sigCh
	log.Println("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	audit.Stop()
	notifyStop()
	log.Println("Bye")
}

func writeSimple(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}