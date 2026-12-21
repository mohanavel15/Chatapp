package mongo

import (
	"Chatapp/server/database"
	"context"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (m *Mongo) GetPins(channel_id string) ([]database.Pins, int) {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	cursor, err := m.db.Collection("pins").Find(context.TODO(), bson.M{"channel_id": id})
	if err != nil {
		return nil, http.StatusNotFound
	}
	var pins []database.Pins
	if err = cursor.All(context.TODO(), &pins); err != nil {
		return nil, http.StatusNotFound
	}
	return pins, http.StatusOK
}

func (m *Mongo) IsPinned(channel_id string, message_id string) bool {
	channel_object_id, channel_err := primitive.ObjectIDFromHex(channel_id)
	message_object_id, message_err := primitive.ObjectIDFromHex(message_id)
	if channel_err != nil || message_err != nil {
		return false
	}
	return m.db.Collection("pins").FindOne(context.TODO(), bson.M{"channel_id": channel_object_id, "message_id": message_object_id}).Err() == nil
}

func (m *Mongo) CreatePin(pin *database.Pins) int {
	if _, err := m.db.Collection("pins").InsertOne(context.TODO(), pin); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) DeletePin(channel_id string, message_id string) int {
	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return http.StatusBadRequest
	}
	message_object_id, err := primitive.ObjectIDFromHex(message_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := m.db.Collection("pins").DeleteOne(context.TODO(), bson.M{"channel_id": channel_object_id, "message_id": message_object_id}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
