// Copyright 2026-2030 Aptlogica Technologies Pvt Ltd
// Licensed under the Apache License, Version 2.0
// Websites: https://www.aptlogica.com | https://www.serenibase.com
// Support: support@aptlogica.com | support@serenibase.com
package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIKeyHeader carries the key callers of the storage endpoints must send.
const APIKeyHeader = "X-API-Key"

// APIKeyMiddleware refuses requests that don't send apiKey in X-API-Key. An empty apiKey lets every request
// through, so a deployment that hasn't set STORAGE_API_KEY yet keeps working.
func APIKeyMiddleware(apiKey string) gin.HandlerFunc {
	if apiKey == "" {
		return func(c *gin.Context) { c.Next() }
	}

	// Comparing fixed-size hashes keeps the key's length from leaking through timing: ConstantTimeCompare
	// returns early when lengths differ.
	want := sha256.Sum256([]byte(apiKey))
	return func(c *gin.Context) {
		got := sha256.Sum256([]byte(c.GetHeader(APIKeyHeader)))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing API key", "code": "invalid_api_key"})
			return
		}
		c.Next()
	}
}
