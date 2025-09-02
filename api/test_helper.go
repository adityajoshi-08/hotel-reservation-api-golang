package api

import (
	"context"
	"hotel-management-system/db"
	"log"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	test_mongo_uri = "mongodb://localhost:27017"
	// test_db_name   = "hotel_reservation_test"
)

type testdb struct {
	client *mongo.Client
	store  *db.Store
}

func (tdb *testdb) teardown(t *testing.T) {
	if err := tdb.client.Database(db.DBNAME).Drop(context.TODO()); err != nil {
		t.Fatal(err)
	}
}

// IN api/db_test.go
func setup(t *testing.T) *testdb {
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(test_mongo_uri))
	if err != nil {
		log.Fatal(err)
	}

	// Drop the database at the START of the test to ensure a clean slate.
	// This is the crucial fix.
	if err := client.Database(db.DBNAME).Drop(context.TODO()); err != nil {
		log.Fatal(err)
	}

	hotelStore := db.NewMongoHotelStore(client)
	userStore := db.NewMongoUserStore(client)
	roomStore := db.NewMongoRoomStore(client, hotelStore)
	bookingStore := db.NewMongoBookingStore(client)

	return &testdb{
		client: client,
		store: &db.Store{
			Hotel:   hotelStore,
			User:    userStore,
			Room:    roomStore,
			Booking: bookingStore,
		},
	}
}
