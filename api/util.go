package api

import (
	"fmt"
	"hotel-management-system/types"

	"github.com/gofiber/fiber/v2"
)

func GetAuthenticatedUser(c *fiber.Ctx) (*types.User, error) {
	user, ok := c.Context().UserValue("user").(*types.User)
	if !ok {
		return nil, fmt.Errorf("not authorized: User not found in request context")
	}
	return user, nil
}
