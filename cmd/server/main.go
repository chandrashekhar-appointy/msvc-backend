package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type authMeResponse struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/api/public", publicHandler)
	mux.HandleFunc("/api/secure", secureHandler)

	port := envOrDefault("PORT", "8080")
	addr := fmt.Sprintf(":%s", port)
	log.Printf("backend listening on %s", addr)
	if err := http.ListenAndServe(addr, logMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "backend",
		"status":  "ok",
		"time":    time.Now().UTC(),
	})
}

func publicHandler(w http.ResponseWriter, _ *http.Request) {
	authPing, err := callAuthPing()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"service":   "backend",
		"message":   "public data from backend",
		"auth_ping": authPing,
		"time":      time.Now().UTC(),
	})
}

func secureHandler(w http.ResponseWriter, r *http.Request) {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "missing authorization header"})
		return
	}

	user, err := verifyTokenWithAuth(authorization)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"service": "backend",
		"data":    "secure backend payload",
		"user":    user,
		"time":    time.Now().UTC(),
	})
}

func callAuthPing() (map[string]any, error) {
	url := fmt.Sprintf("%s/auth/ping", strings.TrimRight(envOrDefault("AUTH_URL", "http://auth:8081"), "/"))
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("auth ping failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("auth ping failed with status: %d", res.StatusCode)
	}

	var payload map[string]any
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to decode auth ping response: %w", err)
	}
	return payload, nil
}

func verifyTokenWithAuth(authorization string) (map[string]any, error) {
	url := fmt.Sprintf("%s/auth/me", strings.TrimRight(envOrDefault("AUTH_URL", "http://auth:8081"), "/"))
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare auth request: %w", err)
	}
	req.Header.Set("Authorization", authorization)

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth verification failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth rejected token with status: %d", res.StatusCode)
	}

	var payload authMeResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to parse auth response: %w", err)
	}

	return map[string]any{
		"id":    payload.User.ID,
		"email": payload.User.Email,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func envOrDefault(name, fallback string) string {
	value := os.Getenv(name)
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}
