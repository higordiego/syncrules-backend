package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// AuditMiddleware creates middleware that logs all requests for audit
func AuditMiddleware(auditService *service.AuditService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startTime := time.Now()

			// Get user ID from context
			userID, _ := r.Context().Value("userID").(uuid.UUID)
			var userIDPtr *uuid.UUID
			if userID != uuid.Nil {
				userIDPtr = &userID
			}

			// Read request body (we need to restore it after reading)
			var requestBody []byte
			if r.Body != nil {
				bodyBytes, err := io.ReadAll(r.Body)
				if err == nil {
					requestBody = bodyBytes
					// Restore body for handlers
					r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				}
			}

			// Create response writer wrapper to capture response
			responseWriter := &responseWriterWrapper{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
				body:           &bytes.Buffer{},
			}

			// Extract IP address
			ipAddress := getClientIP(r)

			// Determine action and resource type from endpoint
			// Try to get resource ID from route variables first
			var resourceID *uuid.UUID
			if vars := mux.Vars(r); vars != nil {
				if idStr, ok := vars["id"]; ok {
					if id, err := uuid.Parse(idStr); err == nil {
						resourceID = &id
					}
				}
			}

			action, resourceType, extractedID := extractAuditInfo(r)
			if resourceID == nil && extractedID != nil {
				resourceID = extractedID
			}

			// Use the determined resourceID
			_ = resourceID // Will be used in auditReq below

			// Execute handler
			next.ServeHTTP(responseWriter, r)

			// Log audit entry asynchronously (don't block request)
			go func() {
				auditReq := &service.AuditRequest{
					UserID:       userIDPtr,
					Action:       action,
					ResourceType: resourceType,
					ResourceID:   resourceID,
					Method:       r.Method,
					Endpoint:     r.URL.Path + "?" + r.URL.RawQuery,
					IPAddress:    ipAddress,
					UserAgent:    r.UserAgent(),
					RequestBody:  requestBody,
					StartTime:    startTime,
				}

				auditResp := &service.AuditResponse{
					Status:       responseWriter.statusCode,
					ResponseBody: responseWriter.body.Bytes(),
				}

				// Only log errors in response body
				if responseWriter.statusCode >= 400 {
					auditResp.ResponseBody = responseWriter.body.Bytes()
				} else {
					auditResp.ResponseBody = nil
				}

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				_ = auditService.LogOperation(ctx, auditReq, auditResp)
			}()
		})
	}
}

// responseWriterWrapper wraps http.ResponseWriter to capture response
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func (w *responseWriterWrapper) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriterWrapper) Write(b []byte) (int, error) {
	// Capture body only for errors
	if w.statusCode >= 400 {
		w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies/load balancers)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fallback to RemoteAddr
	return r.RemoteAddr
}

// extractAuditInfo extracts action, resource type, and resource ID from request
func extractAuditInfo(r *http.Request) (domain.AuditAction, domain.ResourceType, *uuid.UUID) {
	path := r.URL.Path
	method := r.Method

	// Determine resource type and action based on path and method
	switch {
	case contains(path, "/users"):
		if method == "POST" {
			return domain.AuditActionUserCreate, domain.ResourceTypeUser, nil
		}
		if method == "PUT" {
			return domain.AuditActionUserUpdate, domain.ResourceTypeUser, extractIDFromPath(path)
		}
		if method == "DELETE" {
			return domain.AuditActionUserDelete, domain.ResourceTypeUser, extractIDFromPath(path)
		}
		return domain.AuditActionUserRead, domain.ResourceTypeUser, extractIDFromPath(path)

	case contains(path, "/documents"):
		if method == "POST" {
			if contains(path, "/upload") {
				return domain.AuditActionDocumentUpload, domain.ResourceTypeDocument, nil
			}
			return domain.AuditActionDocumentCreate, domain.ResourceTypeDocument, nil
		}
		if method == "PUT" {
			return domain.AuditActionDocumentUpdate, domain.ResourceTypeDocument, extractIDFromPath(path)
		}
		if method == "DELETE" {
			return domain.AuditActionDocumentDelete, domain.ResourceTypeDocument, extractIDFromPath(path)
		}
		if contains(path, "/move") {
			return domain.AuditActionDocumentMove, domain.ResourceTypeDocument, extractIDFromPath(path)
		}
		return domain.AuditActionDocumentRead, domain.ResourceTypeDocument, extractIDFromPath(path)

	case contains(path, "/mcp-keys"):
		if method == "POST" {
			if contains(path, "/validate") {
				return domain.AuditActionMCPKeyValidate, domain.ResourceTypeMCPKey, extractIDFromPath(path)
			}
			return domain.AuditActionMCPKeyCreate, domain.ResourceTypeMCPKey, nil
		}
		if method == "PUT" {
			return domain.AuditActionMCPKeyUpdate, domain.ResourceTypeMCPKey, extractIDFromPath(path)
		}
		if method == "DELETE" {
			return domain.AuditActionMCPKeyDelete, domain.ResourceTypeMCPKey, extractIDFromPath(path)
		}
		return domain.AuditActionMCPKeyRead, domain.ResourceTypeMCPKey, extractIDFromPath(path)

	case contains(path, "/auth/google"):
		return domain.AuditActionAuthGoogleOAuth, domain.ResourceTypeUser, nil
	case contains(path, "/auth/refresh"):
		return domain.AuditActionAuthRefresh, domain.ResourceTypeUser, nil
	case contains(path, "/auth/logout"):
		return domain.AuditActionUserLogout, domain.ResourceTypeUser, nil

	case contains(path, "/sync"):
		if contains(path, "/ide-connections") {
			if method == "POST" {
				return domain.AuditActionIDEConnectionCreate, domain.ResourceTypeIDEConnection, nil
			}
			if method == "PUT" {
				return domain.AuditActionIDEConnectionUpdate, domain.ResourceTypeIDEConnection, extractIDFromPath(path)
			}
			if method == "DELETE" {
				return domain.AuditActionIDEConnectionDelete, domain.ResourceTypeIDEConnection, extractIDFromPath(path)
			}
		}
		if contains(path, "/settings") && method == "PUT" {
			return domain.AuditActionSyncSettingsUpdate, domain.ResourceTypeMCPSettings, nil
		}
		if contains(path, "/sync") && method == "POST" {
			return domain.AuditActionSyncTrigger, domain.ResourceTypeMCPSettings, nil
		}
	}

	// Default
	return domain.AuditActionSystemWarning, domain.ResourceTypeUser, nil
}

// extractIDFromPath extracts UUID from path
func extractIDFromPath(path string) *uuid.UUID {
	// Simple UUID extraction - looks for UUID pattern in path
	// In production, use route variables from mux
	parts := splitPath(path)
	for _, part := range parts {
		if id, err := uuid.Parse(part); err == nil {
			return &id
		}
	}
	return nil
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func splitPath(path string) []string {
	var parts []string
	current := ""
	for _, char := range path {
		if char == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
