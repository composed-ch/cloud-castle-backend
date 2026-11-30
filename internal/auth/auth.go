package auth

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	signingMethod *jwt.SigningMethodHMAC = jwt.SigningMethodHS512
	authHeader    *regexp.Regexp         = regexp.MustCompilePOSIX("^Bearer (.+)$")
)

type Handler func(http.ResponseWriter, *http.Request)

func IssueToken(secret, username string) (string, error) {
	iat := time.Now()
	exp := iat.Add(time.Hour * 24)
	token := jwt.NewWithClaims(signingMethod, jwt.MapClaims{
		"sub": username,
		"iat": iat.Unix(),
		"exp": exp.Unix(),
	})
	return token.SignedString([]byte(secret))

}

func Authenticated(secret string, handler Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) {
		authorization := strings.TrimSpace(r.Header.Get("Authorization"))
		_, err := ExtractSubject(secret, authorization)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		handler(w, r)
	}
}

func ExtractSubject(secret, authorization string) (string, error) {
	matches := authHeader.FindStringSubmatch(authorization)
	if len(matches) < 1 {
		return "", errors.New("extract bearer token")
	}
	tokenStr := matches[1]
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{signingMethod.Alg()}))
	if err != nil {
		return "", fmt.Errorf("parsing token: %w", err)
	}
	subject, err := token.Claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("get subject from token: %w", err)
	}
	return subject, nil
}
