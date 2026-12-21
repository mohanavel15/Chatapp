package mongo

import (
	"Chatapp/server/database"
	"context"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (m *Mongo) GetBans(channel_id string) ([]database.Ban, int) {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	cursor, err := m.db.Collection("bans").Find(context.TODO(), bson.M{"channel_id": id})
	if err != nil {
		return nil, http.StatusNotFound
	}
	var bans []database.Ban
	if err = cursor.All(context.TODO(), &bans); err != nil {
		return nil, http.StatusNotFound
	}
	return bans, http.StatusOK
}

func (m *Mongo) GetBan(channel_id string, ban_id string) (*database.Ban, int) {
	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	ban_object_id, err := primitive.ObjectIDFromHex(ban_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	var ban database.Ban
	if err = m.db.Collection("bans").FindOne(context.TODO(), bson.M{"channel_id": channel_object_id, "_id": ban_object_id}).Decode(&ban); err != nil {
		return nil, http.StatusNotFound
	}
	return &ban, http.StatusOK
}

func (m *Mongo) CreateBan(b *database.Ban) int {
	if _, err := m.db.Collection("bans").InsertOne(context.TODO(), b); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) IsBanned(channel_id string, user_id string) bool {
	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return false
	}
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return false
	}
	return m.db.Collection("bans").FindOne(context.TODO(), bson.M{"channel_id": channel_object_id, "banned_user": user_object_id}).Err() == nil
}

func (m *Mongo) DeleteBan(channel_id string, ban_id string) int {
	banCollection := m.db.Collection("bans")

	ban_object_id, err := primitive.ObjectIDFromHex(ban_id)
	if err != nil {
		return http.StatusBadRequest
	}

	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return http.StatusBadRequest
	}

	_, err = banCollection.DeleteOne(context.TODO(), bson.M{"channel_id": channel_object_id, "_id": ban_object_id})
	if err != nil {
		return http.StatusNotFound
	}

	return http.StatusOK
}
