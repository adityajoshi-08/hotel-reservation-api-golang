package types

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Booking struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	RoomID         primitive.ObjectID `bson:"roomID" json:"roomID"`
	UserID         primitive.ObjectID `bson:"userID" json:"userID"`
	NumberOfGuests int                `bson:"numberOfGuests" json:"numberOfGuests"`
	FromDate       time.Time          `bson:"fromDate" json:"fromDate"`
	TillDate       time.Time          `bson:"tillDate" json:"tillDate"`
	Cancelled      bool               `bson:"cancelled" json:"cancelled"`
}
