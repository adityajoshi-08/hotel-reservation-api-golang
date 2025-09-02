package api

import (
	"encoding/json"
	"fmt"
	"hotel-management-system/db/fixtures"
	"hotel-management-system/types"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestAdminGetBookings(t *testing.T) {
	db := setup(t)
	defer db.teardown(t)

	var (
		adminUser      = fixtures.AddUser(db.store, "admin", "admin", true)
		user           = fixtures.AddUser(db.store, "james", "foo", false)
		hotel          = fixtures.AddHotel(db.store, "Test Hotel", "Goa", 4, nil)
		room           = fixtures.AddRoom(db.store, "normal", false, 1000, hotel.ID)
		booking        = fixtures.AddBooking(db.store, user.ID, room.ID, time.Now(), time.Now().AddDate(0, 0, 5))
		app            = fiber.New()
		admin          = app.Group("/", JWTAuthentication(db.store.User), AdminAuth)
		bookingHandler = NewBookinghandler(db.store)
	)
	_ = booking
	admin.Get("/", bookingHandler.HandleGetBookings)
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Add("X-Api-Token", CreateTokenFromUser(adminUser))
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("non 200 statue code: %d", resp.StatusCode)
	}
	var bookings []*types.Booking
	if err := json.NewDecoder(resp.Body).Decode(&bookings); err != nil {
		t.Fatal(err)
	}
	if len(bookings) != 1 {
		t.Fatalf("Expected 1 booking, got %d", len(bookings))
	}

	have := bookings[0]
	if have.ID != booking.ID {
		t.Fatalf("Expected booking ID %s, got %s", booking.ID, have.ID)
	}

	if have.UserID != user.ID {
		t.Fatalf("Expected user ID %s, got %s", user.ID, have.UserID)
	}

	fmt.Println("Bookings:", &bookings)

	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Add("X-Api-Token", CreateTokenFromUser(user))
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode == http.StatusOK {
		t.Fatalf("expected a non 200 statue code got : %d", resp.StatusCode)
	}
	// fmt.Println("Booking ID:", booking.ID)
}

func TestUserGetBooking(t *testing.T) {
	db := setup(t)
	defer db.teardown(t)

	var (
		nonAuthUser    = fixtures.AddUser(db.store, "james", "foo", false)
		user           = fixtures.AddUser(db.store, "james", "foo", false)
		hotel          = fixtures.AddHotel(db.store, "Test Hotel", "Goa", 4, nil)
		room           = fixtures.AddRoom(db.store, "normal", false, 1000, hotel.ID)
		booking        = fixtures.AddBooking(db.store, user.ID, room.ID, time.Now(), time.Now().AddDate(0, 0, 5))
		app            = fiber.New()
		route          = app.Group("/", JWTAuthentication(db.store.User))
		bookingHandler = NewBookinghandler(db.store)
	)

	route.Get("/:id", bookingHandler.HandleGetBooking)
	req := httptest.NewRequest("GET", fmt.Sprintf("/%s", booking.ID.Hex()), nil)
	fmt.Println("API Call to " + req.RequestURI)
	req.Header.Add("X-Api-Token", CreateTokenFromUser(user))

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("non 200 statue code: %d", resp.StatusCode)
	}
	var bookingResponse types.Booking
	if err := json.NewDecoder(resp.Body).Decode(&bookingResponse); err != nil {
		t.Fatal(err)
	}
	if bookingResponse.ID != booking.ID {
		t.Fatalf("Expected booking ID %s, got %s", booking.ID, bookingResponse.ID)
	}
	if bookingResponse.UserID != user.ID {
		t.Fatalf("Expected user ID %s, got %s", user.ID, bookingResponse.UserID)
	}

	req = httptest.NewRequest("GET", fmt.Sprintf("/%s", booking.ID.Hex()), nil)
	req.Header.Add("X-Api-Token", CreateTokenFromUser(nonAuthUser))
	fmt.Println("API Call to " + req.RequestURI)

	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode == http.StatusOK {
		t.Fatalf("expected a non 200 statue code got : %d", resp.StatusCode)
	}
}
