package endpoints

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	v3 "github.com/exoscale/egoscale/v3"
	"github.com/jackc/pgx/v5"
)

func TestJSONBodyErrorDoesNotContainBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/password/new", strings.NewReader(`{"password": "topsecret"`))

	_, err := jsonBody[struct{ Password string }](req)

	if err == nil {
		t.Fatal("expected an error for broken JSON")
	}
	if strings.Contains(err.Error(), "topsecret") {
		t.Errorf("error contains the request body: %v", err)
	}
}

func TestAPIAccessStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"no API key for the tenant", fmt.Errorf("get API key for alice: %w", pgx.ErrNoRows), http.StatusForbidden},
		{"database error", errors.New("connection refused"), http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := apiAccessStatus(test.err); got != test.want {
				t.Errorf("status = %d, want %d", got, test.want)
			}
		})
	}
}

func TestExoscaleStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"instance not found", fmt.Errorf("get instance x: %w", v3.ErrNotFound), http.StatusNotFound},
		{"other Exoscale error", fmt.Errorf("start instance x: %w", v3.ErrForbidden), http.StatusBadGateway},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := exoscaleStatus(test.err); got != test.want {
				t.Errorf("status = %d, want %d", got, test.want)
			}
		})
	}
}
