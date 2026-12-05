package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// NewRouter builds the booth API HTTP handler.
func NewRouter(store Store, adminSecret, overrideCode string, limiter Limiter) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, NotFound)
	})
	mux.Handle("GET /booths", requireDeviceID(http.HandlerFunc(listParticipantBooths(store))))
	mux.Handle("POST /booths/{id}/answers", requireDeviceID(postAnswer(store, overrideCode, limiter)))
	if adminSecret != "" {
		admin := http.NewServeMux()
		admin.HandleFunc("GET /admin/booths", listAdminBooths(store))
		admin.HandleFunc("POST /admin/booths", createAdminBooth(store))
		admin.HandleFunc("PUT /admin/booths/{id}", updateAdminBooth(store))
		admin.HandleFunc("DELETE /admin/booths/{id}", deleteAdminBooth(store))
		admin.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			WriteError(w, NotFound)
		})
		authed := adminAuth(adminSecret)(admin)
		mux.Handle("/admin/", authed)
		// why: without it ServeMux redirects /admin to /admin/ before auth,
		// which tells anyone that admin routes are mounted
		mux.Handle("/admin", authed)
	}
	return recoverPanic(mux)
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				log.Printf("api panic: %v", value)
				WriteError(w, Internal)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requireDeviceID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ValidDeviceID(r.Header.Get(DeviceIDHeader)) {
			WriteError(w, InvalidRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func adminAuth(secret string) func(http.Handler) http.Handler {
	expected := sha256.Sum256([]byte(secret))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			given, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			actual := sha256.Sum256([]byte(given))
			if !ok || subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				WriteError(w, Unauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		log.Printf("api encode response: %v", err)
		WriteError(w, Internal)
		return
	}
	writeJSONBody(w, status, body)
}

// writeJSONBody writes already encoded JSON unchanged, so an ETag computed
// over body matches the bytes sent.
func writeJSONBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
