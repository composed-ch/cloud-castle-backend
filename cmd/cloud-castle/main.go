package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/composed-ch/cloud-castle-backend/internal/auth"
	"github.com/composed-ch/cloud-castle-backend/internal/config"
	"github.com/composed-ch/cloud-castle-backend/internal/endpoints"
	"github.com/composed-ch/cloud-castle-backend/internal/middleware"
)

// 1 MiB
const maxBodyBytes = 1 << 20

func main() {
	cfg := config.MustReadConfig()
	if cfg.JWTSecret == "" {
		fmt.Fprintln(os.Stderr, "JWT_SECRET is not set")
		os.Exit(1)
	}
	state, err := endpoints.NewStateful(&cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "initializing state: %v\n", err)
		os.Exit(1)
	}

	if err := http.ListenAndServe("127.0.0.1:8080", handler(state)); err != nil {
		fmt.Fprintf(os.Stderr, "start server: %v\n", err)
		os.Exit(1)
	}
}

func handler(state *endpoints.Stateful) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /canary", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) })
	mux.HandleFunc("POST /login", state.Login)
	mux.HandleFunc("GET /instances", auth.Authenticated(state.Config.JWTSecret, state.GetInstances))
	mux.HandleFunc("GET /instance/{id}/state", auth.Authenticated(state.Config.JWTSecret, state.GetInstanceState))
	mux.HandleFunc("POST /instance/{id}/start", auth.Authenticated(state.Config.JWTSecret, state.StartInstance))
	mux.HandleFunc("POST /instance/{id}/stop", auth.Authenticated(state.Config.JWTSecret, state.StopInstance))
	mux.HandleFunc("POST /password/reset", state.ResetPassword)
	mux.HandleFunc("POST /password/new", state.NewPassword)
	return middleware.AllowCORS(http.MaxBytesHandler(mux, maxBodyBytes))
}
