package utils

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// асинхронный аудит-лог на базе канала и пула воркеров
// Развязывает горячий путь HTTP-обработчика и медленный ввод-вывод
// что критично для достижения latency < 10 мс под нагрузкой
type AuditLogger struct {
	ch chan string
	wg sync.WaitGroup
}

// запускает пул воркеров для асинхронной записи audit log.
func NewAuditLogger(workers, bufferSize int) *AuditLogger {
	al := &AuditLogger{ch: make(chan string, bufferSize)}
	for i := 0; i < workers; i++ {
		al.wg.Add(1)
		go al.worker()
	}
	return al
}

// неблокирующая постановка записи в очередь
// чтобы не блокировать обработку запросов под пиковой нагрузкой
func (al *AuditLogger) Log(action string, userID int) {
	select {
	case al.ch <- fmt.Sprintf("[%s] action=%s user_id=%d",
		time.Now().UTC().Format(time.RFC3339Nano), action, userID):
	default:
	}
}

//  асинхронная запись ошибок
func (al *AuditLogger) LogError(action string, userID int, err error) {
	select {
	case al.ch <- fmt.Sprintf("[%s] ERROR action=%s user_id=%d err=%v",
		time.Now().UTC().Format(time.RFC3339Nano), action, userID, err):
	default:
	}
}

func (al *AuditLogger) worker() {
	defer al.wg.Done()
	for entry := range al.ch {
		log.Println("AUDIT:", entry)
	}
}

// корректно завершает воркеров и сбрасывает очередь
func (al *AuditLogger) Stop() {
	close(al.ch)
	al.wg.Wait()
}

// демонстрация конкурентной отправки уведомлений
// Возвращает функцию-отправку и функцию остановки воркеров
func StartNotifications(workers int) (send func(string), shutdown func()) {
	ch := make(chan string, 4096)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for msg := range ch {
				log.Println("NOTIFY:", msg)
			}
		}()
	}

	send = func(msg string) {
		select {
		case ch <- msg:
		default:
		}
	}

	shutdown = func() {
		close(ch)
		wg.Wait()
	}
	return
}