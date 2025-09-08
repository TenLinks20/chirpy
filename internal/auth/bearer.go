package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authValue := headers.Get("Authorization")
	if authValue == "" {
		return "", errors.New("field doesn't exist")
	}

	fields := strings.Fields(authValue)
	if len(fields) != 2 {
		return "", errors.New("error extracting token")
	}
	return fields[1], nil
}