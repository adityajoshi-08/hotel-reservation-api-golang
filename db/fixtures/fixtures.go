package fixtures

import (
	"context"
	"fmt"
	"hotel-management-system/db"
	"hotel-management-system/types"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddUser(store *db.Store, fn, ln string, admin bool) *types.User {
	user, err := types.NewUserFromParams(types.CreateUserParams{
		FirstName: fn,
		LastName:  ln,
		Email:     fmt.Sprintf("%s@%s.com", fn, ln),
		Password:  fmt.Sprintf("%s_%s", fn, ln),
	})
	if err != nil {
		fmt.Println(err)
	}

	user.IsAdmin = admin

	insertedUser, err := store.User.InsertUser(context.TODO(), user)
	if err != nil {
		log.Fatal("Failed to insert user: " + err.Error())
	}
	return insertedUser
}

func AddHotel(store *db.Store, name, loc string, rating int, rooms []primitive.ObjectID) *types.Hotel {
	var roomIDs = rooms
	if rooms == nil {
		roomIDs = []primitive.ObjectID{}
	}
	hotel := types.Hotel{
		Name:     name,
		Location: loc,
		Rooms:    roomIDs,
		Rating:   rating,
	}
	insertedHotel, err := store.Hotel.Insert(context.TODO(), &hotel)
	if err != nil {
		log.Fatal("Failed to insert hotel: " + err.Error())
	}
	return insertedHotel
}

func AddRoom(store *db.Store, size string, ss bool, price float64, hid primitive.ObjectID) *types.Room {
	room := &types.Room{
		Size:    size,
		Seaside: ss,
		Price:   price,
		HotelID: hid,
	}
	insertedRoom, err := store.Room.InsertRoom(context.TODO(), room)
	if err != nil {
		log.Fatal("Failed to insert room: " + err.Error())
	}
	return insertedRoom
}

func AddBooking(store *db.Store, uid, rid primitive.ObjectID, from, till time.Time) *types.Booking {
	booking := &types.Booking{
		RoomID:         rid,
		UserID:         uid,
		NumberOfGuests: 2,
		FromDate:       from,
		TillDate:       till,
	}
	if _, err := store.Booking.InsertBooking(context.Background(), booking); err != nil {
		log.Fatal("Failed to insert booking: " + err.Error())
	}
	return booking
}
