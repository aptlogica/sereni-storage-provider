// Copyright 2026-2030 Aptlogica Technologies Pvt Ltd
// Licensed under the Apache License, Version 2.0
// Websites: https://www.aptlogica.com | https://www.serenibase.com
// Support: support@aptlogica.com | support@serenibase.com
package tests

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aptlogica/sereni-storage-provider/internal/api/handlers"
	"github.com/aptlogica/sereni-storage-provider/internal/api/routes"
	app_errors "github.com/aptlogica/sereni-storage-provider/internal/app-errors"
	"github.com/aptlogica/sereni-storage-provider/internal/config"
	"github.com/aptlogica/sereni-storage-provider/internal/providers/storage/rustfs"
	s3Pkg "github.com/aptlogica/sereni-storage-provider/internal/providers/storage/s3"
	"github.com/aptlogica/sereni-storage-provider/internal/services"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/gin-gonic/gin"
)

func storageRouter(provider *mockStorageProviderService, maxUpload int64, apiKey string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	service := services.NewStorageService(provider)
	router := gin.New()
	routes.SetupRoutes(router, handlers.NewStorageHandler(service, maxUpload, nil), handlers.NewHealthHandler(service), apiKey)
	return router
}

func uploadRequest(t *testing.T, filename, contentType string, body []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(body)
	if contentType != "" {
		_ = w.WriteField("content_type", contentType)
	}
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/upload", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func TestStorageRoutesNeedTheAPIKey(t *testing.T) {
	provider := &mockStorageProviderService{HealthCheckFn: func(context.Context) error { return nil }}
	router := storageRouter(provider, 1024, "secret")
	storageRoutes := [][2]string{
		{http.MethodPost, "/api/v1/storage/upload"}, {http.MethodGet, "/api/v1/storage/download"},
		{http.MethodDelete, "/api/v1/storage/delete"}, {http.MethodGet, "/api/v1/storage/consumption"},
	}
	for _, r := range storageRoutes {
		// Without its parameters an accepted request is 400
		for key, want := range map[string]int{"": 401, "wrong": 401, "secret": 400} {
			req := httptest.NewRequest(r[0], r[1], nil)
			if key != "" {
				req.Header.Set("X-API-Key", key)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != want {
				t.Errorf("%s %s with key %q: got %d, want %d", r[0], r[1], key, rec.Code, want)
			}
		}
	}
	for path, want := range map[string]int{"/api/v1/health": 200, "/uploads/file.txt": 404} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("GET %s without a key: got %d, want %d", path, rec.Code, want)
		}
	}
}

func TestUploadKeepsTheContentTypeItIsSent(t *testing.T) {
	for sent, want := range map[string]string{"application/octet-stream": "application/octet-stream", "": "image/svg+xml"} {
		var stored string
		provider := &mockStorageProviderService{UploadFn: func(_ context.Context, _ string, _ io.Reader, _ int64, contentType string) (string, error) {
			stored = contentType
			return "", nil
		}}
		rec := httptest.NewRecorder()
		storageRouter(provider, 1024, "").ServeHTTP(rec, uploadRequest(t, "logo.svg", sent, []byte("<svg/>")))
		if rec.Code != http.StatusOK || stored != want {
			t.Errorf("content_type %q: status %d, stored %q, want %q", sent, rec.Code, stored, want)
		}
	}
}

func TestUploadOverTheLimit(t *testing.T) {
	router := storageRouter(&mockStorageProviderService{}, 1024, "")
	// Just over the limit, and over the cap of the whole body
	for _, size := range []int{1025, 3 << 20} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, uploadRequest(t, "big.bin", "", make([]byte, size)))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("%d bytes: got %d, want 413", size, rec.Code)
		}
	}
}

func TestDownloadOfAMissingObject(t *testing.T) {
	missing := func(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "NoSuchKey"}
	}
	s3Provider := &s3Pkg.S3StorageProvider{Client: &mockS3Client{getObjectFunc: missing}, Bucket: "b"}
	if _, err := s3Provider.Download(context.Background(), "x"); !errors.Is(err, app_errors.FileNotFound) {
		t.Errorf("s3: got %v, want FileNotFound", err)
	}
	rustfsProvider := &rustfs.RustFSStorageProvider{Client: &mockS3Client{getObjectFunc: missing}, Bucket: "b"}
	if _, err := rustfsProvider.Download(context.Background(), "x"); !errors.Is(err, app_errors.FileNotFound) {
		t.Errorf("rustfs: got %v, want FileNotFound", err)
	}
}

func TestAPIKeyFromEnvironment(t *testing.T) {
	t.Setenv("STORAGE_API_KEY", " key ")
	cfg, err := config.LoadConfig()
	if err != nil || cfg.Server.APIKey != "key" {
		t.Errorf("got %q, %v", cfg.Server.APIKey, err)
	}
}
