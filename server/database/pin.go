package database

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
)

func (db *Database) GetPins(channel_id string) ([]Pins, int) {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	cursor, err := db.Mongo.Collection("pins").Find(context.TODO(), bson.M{"channel_id": id})
	if err != nil {
		return nil, http.StatusNotFound
	}
	var pins []Pins
	if err = cursor.All(context.TODO(), &pins); err != nil {
		return nil, http.StatusNotFound
	}
	return pins, http.StatusOK
}

func (db *Database) IsPinned(channel_id string, message_id string) bool {
	channel_object_id, channel_err := primitive.ObjectIDFromHex(channel_id)
	message_object_id, message_err := primitive.ObjectIDFromHex(message_id)
	if channel_err != nil || message_err != nil {
		return false
	}
	return db.Mongo.Collection("pins").FindOne(context.TODO(), bson.M{"channel_id": channel_object_id, "message_id": message_object_id}).Err() == nil
}

func (db *Database) CreatePin(pin *Pins) int {
	if _, err := db.Mongo.Collection("pins").InsertOne(context.TODO(), pin); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (db *Database) DeletePin(channel_id string, message_id string) int {
	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return http.StatusBadRequest
	}
	message_object_id, err := primitive.ObjectIDFromHex(message_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := db.Mongo.Collection("pins").DeleteOne(context.TODO(), bson.M{"channel_id": channel_object_id, "message_id": message_object_id}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
