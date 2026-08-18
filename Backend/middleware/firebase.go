package middleware

import (
	"net/http"
	"strings"

	"go-webapp-vuejs-firebase-quickstart/services"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

type FirebaseAuthMiddleware struct {
	Skipper  middleware.Skipper
	firebase *services.FirebaseService
}

func NewFirebaseAuthMiddleware(
	firebase *services.FirebaseService,
) *FirebaseAuthMiddleware {
	return &FirebaseAuthMiddleware{
		firebase: firebase,
		Skipper:  middleware.DefaultSkipper,
	}
}

func (f *FirebaseAuthMiddleware) Verify(
	next echo.HandlerFunc,
) echo.HandlerFunc {
	return func(c echo.Context) error {
		if f.Skipper(c) {
			return next(c)
		}

		authHeader := c.Request().Header.Get(echo.HeaderAuthorization)

		if authHeader == "" ||
			!strings.HasPrefix(authHeader, "Bearer ") {
			return echo.NewHTTPError(
				http.StatusUnauthorized,
				"missing bearer token",
			)
		}

		token := strings.TrimSpace(
			strings.TrimPrefix(authHeader, "Bearer "),
		)

		if token == "" {
			return echo.NewHTTPError(
				http.StatusUnauthorized,
				"empty bearer token",
			)
		}

		authToken, err := f.firebase.Verify(token)
		if err != nil {
			return echo.NewHTTPError(
				http.StatusUnauthorized,
				"invalid Firebase token",
			)
		}

		c.Set("UID", authToken.UID)

		return next(c)
	}
}

func firebaseAuthSkipper(c echo.Context) bool {
	return false
}
