package handlers

import (
	"crypto/subtle"
	"log"
	"net/http"
	"os"
)

// AdminAuthMiddleware gates /admin routes behind the ADMIN_PASSWORD env var.
// The password is never logged. If ADMIN_PASSWORD is unset, admin routes are disabled.
func AdminAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := os.Getenv("ADMIN_PASSWORD")
		if expected == "" {
			http.Error(w, "Admin disabled: ADMIN_PASSWORD not set", http.StatusForbidden)
			return
		}

		var adminPassword string
		if r.Method == http.MethodGet {
			adminPassword = r.URL.Query().Get("admin_pass")
		} else if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Failed to parse form", http.StatusBadRequest)
				return
			}
			adminPassword = r.FormValue("admin_pass")
		}

		if subtle.ConstantTimeCompare([]byte(adminPassword), []byte(expected)) != 1 {
			log.Printf("admin: unauthorized %s %s", r.Method, r.URL.Path)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
