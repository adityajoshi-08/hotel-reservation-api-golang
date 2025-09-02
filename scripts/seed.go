package main

import (
	"context"
	"fmt"
	"hotel-management-system/api"
	"hotel-management-system/db"
	"hotel-management-system/db/fixtures"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client       *mongo.Client
	roomStore    db.RoomStore
	hotelStore   db.HotelStore
	userStore    db.UserStore
	bookingStore db.BookingStore
	ctx          = context.Background()
)

func main() {
	fmt.Println("Seeding the DB")
	var err error
	client, err = mongo.Connect(context.TODO(), options.Client().ApplyURI(db.DBURI))
	if err != nil {
		panic("Failed to connect to MongoDB: " + err.Error())
	}
	if err := client.Database(db.DBNAME).Drop(ctx); err != nil {
		log.Fatal("Failed to drop database: ", err)
	}
	// FIXED CODE
	hotelStore = db.NewMongoHotelStore(client)
	roomStore = db.NewMongoRoomStore(client, hotelStore)
	userStore = db.NewMongoUserStore(client)
	bookingStore = db.NewMongoBookingStore(client)

	// You can still create this if other parts of your code need it
	store := &db.Store{
		User:    userStore,
		Room:    roomStore,
		Booking: bookingStore,
		Hotel:   hotelStore,
	}

	user := fixtures.AddUser(store, "aditya", "kumar", false)
	admin := fixtures.AddUser(store, "aditya", "joshi", true)
	hotel := fixtures.AddHotel(store, "Lalu Ram ki Hotel", "Dewas", 5, nil)
	room := fixtures.AddRoom(store, "large", true, 3000, hotel.ID)
	booking := fixtures.AddBooking(store, user.ID, room.ID, time.Now(), time.Now().AddDate(0, 0, 5))
	fmt.Println("User -->", api.CreateTokenFromUser(user))
	fmt.Println("Admin -->", api.CreateTokenFromUser(admin))
	fmt.Println("Hotel -->", hotel.ID)
	fmt.Println("Room -->", room.ID)
	fmt.Println("Booking -->", booking.ID)
	fmt.Println("Seeding completed successfully")
}
