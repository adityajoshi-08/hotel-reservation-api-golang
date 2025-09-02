package api

import (
	"fmt"
	"hotel-management-system/types"

	"github.com/gofiber/fiber/v2"
)

func AdminAuth(c *fiber.Ctx) error {
	user, ok := c.Context().UserValue("user").(*types.User)
	if !ok {
		return fmt.Errorf("not authorized: User not found in request context")
	}
	if !user.IsAdmin {
		return fmt.Errorf("not authorized: User is not an admin")
	}

	return c.Next()
}
