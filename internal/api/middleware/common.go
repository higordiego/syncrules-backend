package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/syncrules/backend/internal/domain"
)

// Logging logs HTTP requests
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Printf(
			"%s %s %s %v",
			r.Method,
			r.RequestURI,
			r.RemoteAddr,
			time.Since(start),
		)
	})
}

// Recovery recovers from panics
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				writeErrorResponse(w, domain.NewAppError(domain.ErrCodeInternal, "Internal server error"), http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// CORS handles CORS headers
// Allows all origins for development, should be restricted in production
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get origin from request
		origin := r.Header.Get("Origin")
		
		// Allow all origins for development (frontend can be on any port)
		// In production, this should be restricted to specific domains
		if origin != "" {
			// Allow the requesting origin
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			// Fallback to allow all if no origin header
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		
		// Allow all common HTTP methods
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		
		// Allow all common headers
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, Accept, Origin")
		
		// Expose custom headers to frontend
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID, Content-Type")
		
		// Allow credentials (cookies, authorization headers)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		
		// Handle preflight OPTIONS requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// writeErrorResponse writes an error response in JSON format
func writeErrorResponse(w http.ResponseWriter, err *domain.AppError, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": false,
		"error": map[string]interface{}{
			"code":    err.Code,
			"message": err.Message,
		},
	}

	if len(err.Details) > 0 {
		response["error"].(map[string]interface{})["details"] = err.Details
	}

	json.NewEncoder(w).Encode(response)
}

// writeSuccessResponse writes a success response in JSON format
func writeSuccessResponse(w http.ResponseWriter, data interface{}, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}

	if message != "" {
		response["message"] = message
	}

	json.NewEncoder(w).Encode(response)
}
