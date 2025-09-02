package api

import (
	"fmt"
	"hotel-management-system/db"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthentication(userStore db.UserStore) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Get("X-Api-Token")
		if token == "" {
			return ErrUnauthorized()
		}

		fmt.Println("Token received:", token)
		claims, err := validateToken(token)
		if err != nil {
			return err
		}

		expires := int64(claims["expires"].(float64))
		if time.Now().Unix() > expires {
			return NewError(http.StatusUnauthorized, "Token has expired")
		}
		fmt.Println("Token claims:", claims)
		fmt.Println("Expires:", expires)
		userID := claims["userID"].(string)
		user, err := userStore.GetUserByID(c.Context(), userID)
		if err != nil {
			return ErrUnauthorized()
		}
		c.Context().SetUserValue("user", user)
		return c.Next()
	}
}

func validateToken(tokenString string) (jwt.MapClaims, error) {
	secret := os.Getenv("JWT_SECRET")
	fmt.Println("JWT Secret:", secret)
	hmacSampleSecret := []byte(secret)
	// tokenString := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJmb28iOiJiYXIiLCJuYmYiOjE0NDQ0Nzg0MDB9.u1riaD1rW97opCoAuRCTy4w58Br-Zk-bh7vLiRIsrpU"

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return hmacSampleSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		fmt.Println(err)
		return nil, ErrUnauthorized()
	}

	if !token.Valid {
		return nil, NewError(http.StatusUnauthorized, "Invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, NewError(http.StatusUnauthorized, "Invalid token claims")
	} else {
		fmt.Println(err)
	}
	return claims, nil
}
