package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hotel-management-system/db"
	"hotel-management-system/types"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestAuthenticateWithWrongPasswordFailure(t *testing.T) {
	tdb := setup(t)
	defer tdb.teardown(t)

	app := fiber.New()
	authHandler := NewAuthHandler(tdb.store.User)

	app.Post("/auth", authHandler.HandleAuthenticate)

	params := AuthParams{
		Email:    "adityajoshi304@gmail.com",
		Password: "wrong_password",
	}

	b, _ := json.Marshal(params)
	req := httptest.NewRequest("POST", "/auth", bytes.NewReader(b))
	req.Header.Add("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Error(err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var genResp genericResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		t.Error("Failed to decode response:", err)
	}
	if genResp.Type != "error" {
		t.Fatalf("Expected error type, got %s", genResp.Type)
	}

	if genResp.Message != "Invalid credentials" {
		t.Fatalf("Expected error message 'Invalid credentials', got '%s'", genResp.Message)
	}
}

func TestAuthenticateSuccess(t *testing.T) {
	tdb := setup(t)
	defer tdb.teardown(t)
	insertedUser := insertTestUser(t, tdb.store.User)

	app := fiber.New()
	authHandler := NewAuthHandler(tdb.store.User)

	app.Post("/auth", authHandler.HandleAuthenticate)

	params := AuthParams{
		Email:    "adityajoshi304@gmail.com",
		Password: "123456789",
	}

	b, _ := json.Marshal(params)
	req := httptest.NewRequest("POST", "/auth", bytes.NewReader(b))
	req.Header.Add("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Error(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var authResponse AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResponse); err != nil {
		t.Error("Failed to decode response:", err)
	}

	if authResponse.Token == "" {
		t.Fatalf("Expected non-empty token, got empty token")
	}

	insertedUser.EncryptedPassword = ""

	if !reflect.DeepEqual(insertedUser, authResponse.User) {
		t.Errorf("Expected user %+v, got %+v", insertedUser, authResponse.User)
	}

	fmt.Println(resp)
}

func insertTestUser(t *testing.T, userStore db.UserStore) *types.User {
	user, err := types.NewUserFromParams(types.CreateUserParams{
		FirstName: "Aditya",
		LastName:  "Joshi",
		Email:     "adityajoshi304@gmail.com",
		Password:  "123456789",
	})
	if err != nil {
		fmt.Println(err)
	}

	insertedUser, err := userStore.InsertUser(context.TODO(), user)
	if err != nil {
		t.Fatal("Failed to insert user: " + err.Error())
	}
	return insertedUser
}
