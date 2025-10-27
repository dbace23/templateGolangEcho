package common

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func JWTAuth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, echo.Map{"message": "missing bearer token"})
			}
			raw := strings.TrimPrefix(h, "Bearer ")
			tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return []byte(secret), nil })
			if err != nil || !tok.Valid {
				return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token"})
			}
			if claims, ok := tok.Claims.(jwt.MapClaims); ok {
				if v, ok := claims["sub"].(float64); ok {
					c.Set("user_id", uint(v))
				}
				c.Set("claims", claims)
			}
			return next(c)
		}
	}
}
