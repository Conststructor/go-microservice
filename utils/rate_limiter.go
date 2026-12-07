package utils

import (
	"net/http"

	"golang.org/x/time/rate"
)

// Глобальный rate limiter: 1000 req/s, burst 5000 для сглаживания пиков
var limiter = rate.NewLimiter(rate.Limit(1000), 5000)

// middleware ограничения частоты запросов для gorilla/mux
// Возвращает 429 Too Many Requests при превышении лимита
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"error":"too many requests"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// статистика лимитера для отладки/мониторинга
func LimiterStats() (limit rate.Limit, burst int) {
	return limiter.Limit(), limiter.Burst()
}