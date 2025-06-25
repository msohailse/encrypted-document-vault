package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Visit represents a single visit with IP, fingerprint, and timestamp
type Visit struct {
	IP          string    `json:"ip" bson:"ip"`
	Fingerprint string    `json:"fingerprint" bson:"fingerprint"`
	VisitedAt   time.Time `json:"visitedAt" bson:"visitedAt"`
}

type Share struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserId          primitive.ObjectID   `json:"userId" bson:"userId"`         // Who is sharing
	SharedWith      []string             `json:"sharedWith" bson:"sharedWith"` // Recipients (Users)
	FileIDs         []primitive.ObjectID `json:"fileIds" bson:"fileIds"`       // Files being shared
	Link            string               `json:"link" bson:"link"`
	WaterMark       string               `json:"watermark" bson:"watermark"`
	ExpiryTimeInMin string               `json:"expiryTimeInMin" bson:"expiryTimeInMin"`
	IsExpired       bool                 `json:"isExpired" bson:"isExpired"`
	Visited         []Visit              `json:"visited" bson:"visited"` // Array of visits with IP, fingerprint, and timestamp
	CreatedAt       time.Time            `bson:"createdAt"`
	UpdatedAt       time.Time            `bson:"updatedAt"`
}

func (Share) CollectionName() string {
	return "share"
}
