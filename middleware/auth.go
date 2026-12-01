package middleware

import (
	"errors"
	"os"
	"strings"

	"gobackend/pkg"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func Protectedws() fiber.Handler {
	return protected(false)
}

func Protected() fiber.Handler {
	return protected(true)
}

func protected(useHeader bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		var tokenString string
		if useHeader {
			authorization := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
			parts := strings.Fields(authorization)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				tokenString = parts[1]
			}
		} else {
			tokenString = strings.TrimSpace(c.Query("token"))
		}

		if tokenString == "" {
			return jwtError(c, errors.New("Missing or malformed JWT"))
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(os.Getenv("JWT_KEY")), nil
		}, jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"}))
		if err != nil {
			return jwtError(c, err)
		}
		if !token.Valid {
			return jwtError(c, errors.New("Invalid or expired JWT"))
		}

		c.Locals("user", token)
		return c.Next()
	}
}

func jwtError(c fiber.Ctx, err error) error {
	if err.Error() == "Missing or malformed JWT" {
		c.Status(fiber.StatusBadRequest)
		return c.JSON(fiber.Map{"status": "error", "message": "Missing or malformed JWT", "data": nil})
	} else {
		c.Status(fiber.StatusUnauthorized)
		return c.JSON(fiber.Map{"status": "error", "message": "Invalid or expired JWT", "data": nil})
	}
}

func IsSuperAdmin(c fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	issuperadmin := claims["issuperadmin"].(bool)
	if !issuperadmin {
		return pkg.CredentionProtect("Action Need as super admin")
	} else {
		return c.Next()
	}
}
