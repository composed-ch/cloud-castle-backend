package endpoints

import (
	"net/http/httptest"
	"strings"
	"testing"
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
