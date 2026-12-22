package kodo_storage

import (
	"context"
	"os"
	"testing"

	s3_storage "github.com/storage-lock/go-s3-storage"
	storage_test_helper "github.com/storage-lock/go-storage-test-helper"
	"github.com/stretchr/testify/assert"
)

// useSSL 让测试可以指向本地 HTTP 端点；生产默认走 TLS。
func useSSLFromEnv(key string) bool {
	v := os.Getenv(key)
	if v == "" {
		return true
	}
	return v != "false" && v != "0"
}

func TestKodoStorage(t *testing.T) {
	endpoint := os.Getenv("STORAGE_LOCK_KODO_ENDPOINT")
	accessKey := os.Getenv("STORAGE_LOCK_KODO_ACCESS_KEY")
	secretKey := os.Getenv("STORAGE_LOCK_KODO_SECRET_KEY")
	bucket := os.Getenv("STORAGE_LOCK_KODO_BUCKET")

	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		t.Skip("Kodo credentials not set, skipping test")
	}

	ctx := context.Background()
	cm := s3_storage.NewS3ConnectionManagerFromEndpoint(endpoint, accessKey, secretKey, useSSLFromEnv("STORAGE_LOCK_KODO_USE_SSL"))
	s, err := NewKodoStorage(ctx, &s3_storage.S3StorageOptions{
		ConnectionManager: cm,
		BucketName:        bucket,
		KeyPrefix:         storage_test_helper.TestTableName,
	})
	assert.Nil(t, err)
	storage_test_helper.TestStorage(t, s)
}
