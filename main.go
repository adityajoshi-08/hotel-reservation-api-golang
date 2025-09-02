package main

import (
	"context"
	"flag"
	"hotel-management-system/api"
	"hotel-management-system/db"
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const dbURI = "mongodb://localhost:27017"

// Create a new fiber instance with custom config
var config = fiber.Config{
	// Override default error handler
	ErrorHandler: func(ctx *fiber.Ctx, err error) error {
		// Status code defaults to 500
		if apiError, ok := err.(api.Error); ok {
			return ctx.Status(apiError.Code).JSON(apiError)
		}
		apiError := api.NewError(http.StatusInternalServerError, err.Error())
		return ctx.Status(apiError.Code).JSON(apiError)
	},
}

// ...

func main() {

	mongoEndpoint := os.Getenv("MONGO_DB_URL")
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(mongoEndpoint))
	if err != nil {
		panic("Failed to connect to MongoDB: " + err.Error())
	}

	var (
		hotelStore   = db.NewMongoHotelStore(client)
		roomStore    = db.NewMongoRoomStore(client, hotelStore)
		userStore    = db.NewMongoUserStore(client)
		bookingStore = db.NewMongoBookingStore(client)
		store        = &db.Store{
			Hotel:   hotelStore,
			Room:    roomStore,
			User:    userStore,
			Booking: bookingStore,
		}

		// Handler Initialization
		userHandler    = api.CreateNewUserHandler(userStore)
		hotelHandler   = api.NewHotelHandler(store)
		authHandler    = api.NewAuthHandler(userStore)
		roomHandler    = api.NewRoomHandler(store)
		bookingHandler = api.NewBookinghandler(store)

		app = fiber.New(config)

		apiv1 = app.Group("api/v1", api.JWTAuthentication(userStore))
		admin = apiv1.Group("admin", api.AdminAuth)
		api   = app.Group("api")
	)

	app.Get("/", handleDefault)

	// auth
	api.Post("/auth", authHandler.HandleAuthenticate)

	// User Handlers
	apiv1.Get("/user", userHandler.HandleGetUsers)
	apiv1.Get("/user/:id", userHandler.HandleGetUserByID)
	apiv1.Post("/user", userHandler.HandlePostUser)
	apiv1.Delete("/user/:id", userHandler.HandleDeleteUser)
	apiv1.Put("/user/:id", userHandler.HandlePutUser)

	// Hotel Handlers
	apiv1.Get("/hotel", hotelHandler.HandleGetHotels)
	apiv1.Get("/hotel/:id/rooms", hotelHandler.HandleGetRooms)
	apiv1.Get("/hotel/:id", hotelHandler.HandleGetHotel)

	apiv1.Get("room", roomHandler.HandleGetRooms)
	apiv1.Post("room/:id/book", roomHandler.HandleBookRoom)

	apiv1.Get("/booking/:id", bookingHandler.HandleGetBooking)
	apiv1.Get("/booking/:id/cancel", bookingHandler.HandleCancelBooking)

	// Admin Routes
	admin.Get("/booking", bookingHandler.HandleGetBookings)
	// TODO: API for cancelling a booking
	// Start the server
	listenAddr := os.Getenv("HTTP_LISTEN_ADDRESS")
	app.Listen(listenAddr)
}

func handleDefault(c *fiber.Ctx) error {
	return c.JSON(map[string]string{
		"msg": "Hello World",
	})
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file" + err.Error())
	}
}
