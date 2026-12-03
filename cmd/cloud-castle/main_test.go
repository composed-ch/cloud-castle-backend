package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/composed-ch/cloud-castle-backend/internal/config"
	"github.com/composed-ch/cloud-castle-backend/internal/endpoints"
)

func TestRejectsOversizedBody(t *testing.T) {
	for _, path := range []string{"/login", "/password/reset", "/password/new"} {
		t.Run(path, func(t *testing.T) {
			body := `{"email":"` + strings.Repeat("x", 2<<20) + `"}`
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
			rec := httptest.NewRecorder()

			// Pass a state without a database, so a body that gets past the limit
			// panics on the nil pool instead of passing with some other 400.
			handler(&endpoints.Stateful{Config: &config.Config{}}).ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestStartAndStopOnlyAcceptPost(t *testing.T) {
	tests := []struct {
		method string
		want   int
	}{
		{http.MethodGet, http.StatusMethodNotAllowed},
		{http.MethodPost, http.StatusUnauthorized},
	}
	for _, action := range []string{"start", "stop"} {
		for _, test := range tests {
			t.Run(test.method+" "+action, func(t *testing.T) {
				req := httptest.NewRequest(test.method, "/instance/vm-1/"+action, nil)
				rec := httptest.NewRecorder()

				handler(&endpoints.Stateful{Config: &config.Config{}}).ServeHTTP(rec, req)

				if rec.Code != test.want {
					t.Errorf("status = %d, want %d", rec.Code, test.want)
				}
			})
		}
	}
}
