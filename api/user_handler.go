package api

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"hotel-management-system/db"
	"hotel-management-system/types"
)

type UserHandler struct {
	userStore db.UserStore
}

func CreateNewUserHandler(userStore db.UserStore) *UserHandler {
	return &UserHandler{
		userStore: userStore,
	}
}

func (h *UserHandler) HandleGetUserByID(c *fiber.Ctx) error {
	id := c.Params("id")

	user, err := h.userStore.GetUserByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return c.Status(fiber.StatusNotFound).JSON(map[string]string{
				"error": "User not found",
			})
		}
		return err
	}
	return c.JSON(user)
}

func (h *UserHandler) HandleGetUsers(c *fiber.Ctx) error {
	users, err := h.userStore.GetUsers(c.Context())
	if err != nil {
		return ErrNotFound()
	}
	return c.JSON(users)
}

func (h *UserHandler) HandlePostUser(c *fiber.Ctx) error {
	var params types.CreateUserParams
	if err := c.BodyParser(&params); err != nil {
		return ErrBadRequest()
	}
	if err := params.Validate(); err != nil {
		return c.JSON(err)
	}
	user, err := types.NewUserFromParams(params)
	if err != nil {
		return err
	}
	insertedUser, err := h.userStore.InsertUser(c.Context(), user)
	if err != nil {
		return err
	}
	return c.JSON(insertedUser)
}

func (h *UserHandler) HandleDeleteUser(ctx *fiber.Ctx) error {
	userId := ctx.Params("id")
	_ = userId
	if err := h.userStore.DeleteUser(ctx.Context(), userId); err != nil {
		return err
	}
	return ctx.JSON(map[string]string{
		"deleted": userId,
	})
}

func (h *UserHandler) HandlePutUser(ctx *fiber.Ctx) error {
	var (
		// values bson.M
		params types.UpdateUserParams
		userId = ctx.Params("id")
	)
	if err := ctx.BodyParser(&params); err != nil {
		return ErrBadRequest()
	}

	oid, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return ErrInvalidID()
	}

	filter := db.Filter{"_id": oid}
	if err := h.userStore.UpdateUser(ctx.Context(), filter, params); err != nil {
		return err
	}
	return ctx.JSON(map[string]string{
		"updated": userId,
	})
}
