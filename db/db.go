package db

import "os"

// const (
// 	DBNAME     = "hotel-reservation"
// 	TestDBNAME = "hotel-reservation-test"
// 	DBURI      = "mongodb://localhost:27017"
// )

var DBNAME string

func init() {
	DBNAME = os.Getenv("MONGO_DB_NAME")
}
type Store struct {
	User    UserStore
	Hotel   HotelStore
	Room    RoomStore
	Booking BookingStore
}

// func ToObjectID(id string) primitive.ObjectID {
// 	oid, err := primitive.ObjectIDFromHex(id)
// 	if err != nil {
// 		panic("Invalid ObjectID: " + id)
// 	}
// 	return  oid
// }
