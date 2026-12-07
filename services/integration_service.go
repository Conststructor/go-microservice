package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"go-microservice/models"
)

//  интеграция с S3-совместимым хранилищем (MinIO)
type IntegrationService struct {
	client *minio.Client
	bucket string
	enabled bool

	notify func(string) // асинхронная отправка уведомлений
}

//  конфигурация подключения к MinIO
type IntegrationConfig struct {
	Endpoint  string // host:port,"minio:9000"
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

// подключается к MinIO и создаёт бакет
func NewIntegrationService(cfg IntegrationConfig, notify func(string)) *IntegrationService {
	is := &IntegrationService{bucket: cfg.Bucket, notify: notify}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		log.Printf("WARN: minio client init failed: %v (running without S3)", err)
		return is
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		log.Printf("WARN: minio bucket check failed: %v (running without S3)", err)
		return is
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			log.Printf("WARN: minio bucket create failed: %v (running without S3)", err)
			return is
		}
	}

	is.client = client
	is.enabled = true
	log.Printf("Integration service connected to MinIO at %s, bucket=%s", cfg.Endpoint, cfg.Bucket)
	return is
}

//  доступен ли S3-бэкенд
func (is *IntegrationService) Enabled() bool { return is.enabled }

//  ключ объекта в бакете
func (is *IntegrationService) objectKey(id int) string {
	return fmt.Sprintf("users/user-%09d.json", id)
}

//  сохраняет снимок пользователя в S3 (асинхронный вызов из обработчика)
func (is *IntegrationService) SaveUser(ctx context.Context, u models.User) {
	if !is.enabled {
		return
	}
	data, err := json.Marshal(u)
	if err != nil {
		log.Printf("WARN: marshal user %d failed: %v", u.ID, err)
		return
	}
	_, err = is.client.PutObject(ctx, is.bucket, is.objectKey(u.ID),
		bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		log.Printf("WARN: put object user %d failed: %v", u.ID, err)
		return
	}
	is.notifySafe(fmt.Sprintf("user %d saved to S3", u.ID))
}

//  удаляет объект пользователя из S3
func (is *IntegrationService) DeleteUser(ctx context.Context, id int) {
	if !is.enabled {
		return
	}
	err := is.client.RemoveObject(ctx, is.bucket, is.objectKey(id), minio.RemoveObjectOptions{})
	if err != nil {
		log.Printf("WARN: remove object user %d failed: %v", id, err)
		return
	}
	is.notifySafe(fmt.Sprintf("user %d removed from S3", id))
}

func (is *IntegrationService) notifySafe(msg string) {
	if is.notify != nil {
		is.notify(msg)
	}
}