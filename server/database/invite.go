package database

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
)

func (db *Database) GetInvite(code string) (*Invites, int) {
	var invite Invites
	if err := db.Mongo.Collection("invites").FindOne(context.TODO(), bson.M{"invite_code": code}).Decode(&invite); err != nil {
		return nil, http.StatusNotFound
	}
	return &invite, http.StatusOK
}

func (db *Database) CreateInvite(invite *Invites) int {
	if _, err := db.Mongo.Collection("invites").InsertOne(context.TODO(), invite); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (db *Database) GetInvites(channel_id string) ([]Invites, int) {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	cursor, err := db.Mongo.Collection("invites").Find(context.TODO(), bson.M{"channel_id": id})
	if err != nil {
		return nil, http.StatusNotFound
	}
	var invites []Invites
	if err = cursor.All(context.TODO(), &invites); err != nil {
		return nil, http.StatusNotFound
	}
	return invites, http.StatusOK
}

func (db *Database) DeleteInvite(channel_id string, code string) int {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err = db.Mongo.Collection("invites").DeleteOne(context.TODO(), bson.M{"channel_id": id, "invite_code": code}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
