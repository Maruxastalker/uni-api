package bookingutils

import (
	bookingconfig "booking-service/internal/config"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"log/slog"
	"strings"
)

type TokenUtils struct {
	log *slog.Logger
	cfg *bookingconfig.Config
}

func NewTokenUtils(log *slog.Logger, cfg *bookingconfig.Config) *TokenUtils {
	return &TokenUtils{log: log, cfg: cfg}
}

func (tu *TokenUtils) GetClaimsFromToken(inputToken string) (claims jwt.MapClaims, err error) {

	if strings.Contains(inputToken, "Bearer ") {
		inputToken = strings.Replace(inputToken, "Bearer ", "", 1)
	}

	parser := jwt.NewParser(jwt.WithoutClaimsValidation())

	token, err := parser.Parse(inputToken, func(token *jwt.Token) (interface{}, error) {

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(tu.cfg.JWTKey), nil
	})
	if err != nil {
		tu.log.Error("Error parsing token")
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("Invalid token")
}
