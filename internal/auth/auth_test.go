package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractSubjectAcceptsTokenSignedWithSameSecret(t *testing.T) {
	token := mustIssue(t, "secret-a", "alice")

	subject, err := ExtractSubject("secret-a", "Bearer "+token)

	if err != nil || subject != "alice" {
		t.Errorf("subject = %q, err = %v, want alice", subject, err)
	}
}

func TestExtractSubjectRejectsTokenSignedWithOtherSecret(t *testing.T) {
	token := mustIssue(t, "secret-a", "alice")

	if _, err := ExtractSubject("secret-b", "Bearer "+token); err == nil {
		t.Error("expected an error for a token signed with another secret")
	}
}

func TestAuthenticated(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{"valid token", "Bearer " + mustIssue(t, "secret-a", "alice"), http.StatusOK},
		{"no token", "", http.StatusUnauthorized},
		{"token signed with other secret", "Bearer " + mustIssue(t, "secret-b", "alice"), http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/instances", nil)
			req.Header.Set("Authorization", test.authorization)
			rec := httptest.NewRecorder()

			Authenticated("secret-a", func(w http.ResponseWriter, r *http.Request) {})(rec, req)

			if rec.Code != test.want {
				t.Errorf("status = %d, want %d", rec.Code, test.want)
			}
		})
	}
}

func mustIssue(t *testing.T, secret, username string) string {
	t.Helper()
	token, err := IssueToken(secret, username)
	if err != nil {
		t.Fatal(err)
	}
	return token
}
