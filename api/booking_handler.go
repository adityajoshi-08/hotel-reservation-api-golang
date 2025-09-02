package api

import (
	"hotel-management-system/db"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

type BookingHandler struct {
	store *db.Store
}

func NewBookinghandler(store *db.Store) *BookingHandler {
	return &BookingHandler{
		store: store,
	}
}

// TODO: This needs to be admin authorised
func (h *BookingHandler) HandleGetBookings(c *fiber.Ctx) error {
	bookings, err := h.store.Booking.GetBookings(c.Context(), bson.M{})
	if err != nil {
		return ErrNotFound()
	}
	return c.JSON(bookings)
}

func (h *BookingHandler) HandleGetBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	booking, err := h.store.Booking.GetBookingByID(c.Context(), id)
	if err != nil {
		return ErrNotFound()
	}
	user, err := GetAuthenticatedUser(c)
	if err != nil {
		return ErrBadRequest()
	}
	if booking.UserID != user.ID {
		return c.Status(fiber.StatusUnauthorized).JSON(genericResponse{
			Type:    "error",
			Message: "Unauthorized: You can only access your own bookings",
		})
	}
	return c.JSON(booking)
}

func (h *BookingHandler) HandleCancelBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	booking, err := h.store.Booking.GetBookingByID(c.Context(), id)
	if err != nil {
		return ErrNotFound()
	}
	user, err := GetAuthenticatedUser(c)
	if err != nil {
		return ErrBadRequest()
	}
	if booking.UserID != user.ID {
		return c.Status(http.StatusUnauthorized).JSON(genericResponse{
			Type:    "error",
			Message: "Unauthorized: You can only cancel your own bookings",
		})
	}

	if err := h.store.Booking.UpdateBooking(c.Context(), id, bson.M{"cancelled": true}); err != nil {
		return err
	}
	return c.JSON(genericResponse{
		Type:    "success",
		Message: "Booking cancelled successfully",
	})
}
