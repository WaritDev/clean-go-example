package storage

import (
	"context"
	"fmt"
	"io"

	// "log"
	"net/http"
	"net/url"
	"time"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

//go:generate mockery --all --output=./mock_storage --case=underscore --outpkg=mock_storage
type S3Client interface {
	Upload(ctx context.Context, bucketName string, objectName string, file io.Reader, fileSize int64, contentType string) (string, error)
	GetSignedURL(ctx context.Context, bucketName string, objectName string, expires time.Duration) (string, error)
}

type minioClient struct {
	client *minio.Client
}

func NewMinIOClient(ctx context.Context, cfg *configs.Config) S3Client {
	httpClient := &http.Client{
		Transport: http.DefaultTransport,
	}

	client, err := minio.New(cfg.S3.Endpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.S3.AccessKey, cfg.S3.SecretKey, ""),
		Secure:    cfg.S3.UseSSL,
		Transport: httpClient.Transport,
	})
	if err != nil {
		panic(err)
	}

	// // test connection
	// _, err = client.BucketExists(ctx, cfg.S3.BucketName)
	// if err != nil {
	// 	log.Fatal("🚫 Cannot connect to MinIO | ", err)
	// } else {
	// 	log.Println("🫙  Connected to MinIO")
	// }

	return &minioClient{
		client: client,
	}
}

func (m *minioClient) Upload(ctx context.Context, bucketName string, objectName string, file io.Reader, fileSize int64, contentType string) (string, error) {
	_, err := m.client.PutObject(ctx, bucketName, objectName, file, fileSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/%s", bucketName, objectName)

	return url, nil
}

func (m *minioClient) GetSignedURL(ctx context.Context, bucketName string, objectName string, expires time.Duration) (string, error) {
	url, err := m.client.PresignedGetObject(ctx, bucketName, objectName, expires, url.Values{})
	if err != nil {
		return "", err
	}

	return url.String(), nil
}
