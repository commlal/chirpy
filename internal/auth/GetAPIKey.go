package auth

import (
	"errors"
	"strings"
	"net/http"
)

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if len(authHeader) < 1 {
		return "", errors.New("No Authorization header found")
	}
	cleanAuthHeader := strings.TrimSpace(strings.Replace(authHeader, "ApiKey ", "", -1))
	return cleanAuthHeader, nil
}