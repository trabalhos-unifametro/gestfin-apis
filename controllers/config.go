package controllers

import (
	"errors"
	"gestfin-apis/auth"
	"gestfin-apis/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func ValidateTokenSession(c *fiber.Ctx) (auth.JwtClaim, error) {
	tokenString := strings.TrimSpace(c.Get("Authorization"))
	if len(tokenString) >= 7 && strings.EqualFold(tokenString[:7], "Bearer ") {
		tokenString = strings.TrimSpace(tokenString[7:])
	}
	if tokenString == "" {
		return auth.JwtClaim{}, errors.New("Você não tem acesso a essa rota!")
	}

	jwtWrapper := auth.JwtWrapper{SecretKey: utils.GodotEnv("JWT_SECRET_KEY")}
	claims, err := jwtWrapper.ValidateToken(tokenString)
	if err != nil {
		return auth.JwtClaim{}, errors.New("Você não tem acesso a essa rota!")
	}
	return *claims, nil
}
