package oidcadapters

import (
	"context"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var (
	parser *jwt.Parser = jwt.NewParser()
)

func ReadJWTFromFileSystem(tokenFilePath string) OIDCTokenFunc {
	return func(context.Context) (string, error) {
		token, err := os.ReadFile(tokenFilePath)
		if err != nil {
			return "", err
		}
		tokenStr := string(token)
		tokenStr = strings.TrimRight(tokenStr, "\r\n")
		_, _, err = parser.ParseUnverified(tokenStr, jwt.MapClaims{})
		if err != nil {
			return "", err
		}
		return tokenStr, nil
	}
}
