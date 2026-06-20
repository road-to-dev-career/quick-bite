package auth

import (
	"fmt"
	"quick_bite/apperror"
	"quick_bite/db"
	"quick_bite/domains/users"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func RequireRole(required users.UserRole) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			userID, ok := c.Get("UserID").(uuid.UUID)
			if !ok {
				return apperror.ErrUnauthorized
			}

			user, err := users.NewUserRepository(db.GetDB()).Get(userID)
			if err != nil {
				return err
			}

			if user == nil {
				return apperror.ErrConflict
			}

			fmt.Println("role ==", user.Role)
			fmt.Println("required ==", required)

			if user.Role != required {
				return apperror.ErrUnauthorized
			}

			return next(c)
		}
	}

}
