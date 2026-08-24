package http_utils

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	firstTokenPart      = "Bearer"
)

func GetTokenFromHeader(c *gin.Context) (string, error) {

	authHeader := c.Request.Header.Get(authorizationHeader)
	if authHeader == "" {
		return "", errors.New("authorization header not set")
	}

	bearerTokenParts := strings.Split(authHeader, firstTokenPart)
	if len(bearerTokenParts) < 2 {
		return "", errors.New("authorization header has wrong format")
	}

	token := strings.TrimSpace(bearerTokenParts[1])
	if token == "" {
		return "", errors.New("authorization token not set")
	}

	return token, nil
}
