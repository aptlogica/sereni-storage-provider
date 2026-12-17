// Copyright 2026-2030 Aptlogica Technologies Pvt Ltd
// Licensed under the Apache License, Version 2.0
// Websites: https://www.aptlogica.com | https://www.serenibase.com
// Support: support@aptlogica.com | support@serenibase.com
package services

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/aptlogica/sereni-storage-provider/internal/providers/storage/interfaces"
)

type StorageService struct {
	provider interfaces.StorageProvider
}

func NewStorageService(provider interfaces.StorageProvider) *StorageService {
	return &StorageService{
		provider: provider,
	}
}

var reCollapse = regexp.MustCompile(`/+`)

func NormalizePath(path string) string {
	// Convert all backslashes to slashes
	p := strings.ReplaceAll(path, "\\", "/")

	// Collapse multiple slashes into one
	p = reCollapse.ReplaceAllString(p, "/")

	// Clean the path (removes ., .. elements). We intentionally do not
	// allow leading ../ sequences; Clean will reduce them but we also
	// ensure path does not start with '..'
	p = filepath.Clean(p)

	// Convert back to forward slashes (filepath.Clean uses OS separator)
	p = filepath.ToSlash(p)

	if p == "." {
		return ""
	}
	if strings.HasPrefix(p, "..") {
		return ""
	}
	// Trim any leading / to keep object keys relative
	p = strings.TrimLeft(p, "/")
	return p
}

type UploadResponse struct {
	URL        string
	ObjectName string
}

// UploadFile stores file at path. contentType is stored as it is when given: the caller may have lowered an
// active type (SVG, HTML) to application/octet-stream on purpose. Without it the type is the file part's, or
// guessed from the file name.
func (s *StorageService) UploadFile(ctx context.Context, file *multipart.FileHeader, path, contentType string) (UploadResponse, error) {
	src, err := file.Open()
	if err != nil {
		return UploadResponse{}, err
	}
	defer src.Close()

	explicit := contentType != ""
	if !explicit {
		contentType = file.Header.Get("Content-Type")
	}
	// If the client didn't provide a content-type or provided a generic one,
	// try to infer a better value from the file extension. This prevents
	// the storage backend from storing SVGs with `application/octet-stream` which
	// browsers won't render.
	if !explicit && (contentType == "" || contentType == "application/octet-stream") {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext == ".svg" {
			contentType = "image/svg+xml"
		} else if t := mime.TypeByExtension(ext); t != "" {
			contentType = t
		}
	}
	cleanPath := NormalizePath(path)
	if cleanPath == "" {
		// Use filename only
		cleanPath = file.Filename
	}
	// If original path looks like a directory (ends with slash), append filename
	if strings.HasSuffix(path, "/") {
		cleanPath = cleanPath + "/" + file.Filename
	}

	url, err := s.provider.Upload(ctx, NormalizePath(cleanPath), src, file.Size, contentType)
	if err != nil {
		return UploadResponse{}, err
	}

	return UploadResponse{
		URL:        url,
		ObjectName: cleanPath,
	}, nil
}

func (s *StorageService) GetFile(ctx context.Context, path string) (io.ReadCloser, error) {
	return s.provider.Download(ctx, NormalizePath(path))
}

func (s *StorageService) DeleteFile(ctx context.Context, path string) error {
	return s.provider.Delete(ctx, NormalizePath(path))
}

func (s *StorageService) FileExists(ctx context.Context, path string) (bool, error) {
	return s.provider.Exists(ctx, NormalizePath(path))
}

func (s *StorageService) GetFileURL(ctx context.Context, path string) (string, error) {
	return s.provider.GetURL(ctx, NormalizePath(path))
}

func (s *StorageService) HealthCheck(ctx context.Context) error {
	return s.provider.HealthCheck(ctx)
}

// GetSize returns the size in bytes and whether the path is a directory
func (s *StorageService) GetSize(ctx context.Context, path string) (int64, bool, error) {
	cleanPath := NormalizePath(path)
	if cleanPath == "" {
		return 0, false, nil
	}
	return s.provider.GetSize(ctx, cleanPath)
}
