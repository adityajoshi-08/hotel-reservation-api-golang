package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"hotel-management-system/types"
	"net/http/httptest"
	"testing"
)

func TestPostUser(t *testing.T) {
	tdb := setup(t)
	defer tdb.teardown(t)

	app := fiber.New()
	userHandler := CreateNewUserHandler(tdb.store.User)
	app.Post("/user", userHandler.HandlePostUser)

	params := types.CreateUserParams{
		Email:     "hello@test.com",
		FirstName: "test",
		LastName:  "test_lastname",
		Password:  "testpassword",
	}

	b, _ := json.Marshal(params)
	req := httptest.NewRequest("POST", "/user", bytes.NewReader(b))
	req.Header.Add("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	// Check status code first
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		t.Fatalf("Expected status code 200 or 201, got %d", resp.StatusCode)
	}

	// Parse the response body
	var user types.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		t.Fatal("Failed to decode response body:", err)
	}

	// Now run your assertions
	if len(user.ID) == 0 {
		t.Fatal("User ID should not be empty")
	}
	if user.FirstName != params.FirstName {
		t.Fatalf("Expected first name %s, got %s", params.FirstName, user.FirstName)
	}
	if user.LastName != params.LastName {
		t.Fatalf("Expected last name %s, got %s", params.LastName, user.LastName)
	}
	if user.Email != params.Email {
		t.Fatalf("Expected email %s, got %s", params.Email, user.Email)
	}

	fmt.Printf("User created: %+v\n", user)
	fmt.Println("Response status code:", resp.StatusCode)
}
