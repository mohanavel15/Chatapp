package mongo

import (
	"Chatapp/server/database"
	"context"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (m *Mongo) GetInvite(code string) (*database.Invites, int) {
	var invite database.Invites
	if err := m.db.Collection("invites").FindOne(context.TODO(), bson.M{"invite_code": code}).Decode(&invite); err != nil {
		return nil, http.StatusNotFound
	}
	return &invite, http.StatusOK
}

func (m *Mongo) CreateInvite(invite *database.Invites) int {
	if _, err := m.db.Collection("invites").InsertOne(context.TODO(), invite); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) GetInvites(channel_id string) ([]database.Invites, int) {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	cursor, err := m.db.Collection("invites").Find(context.TODO(), bson.M{"channel_id": id})
	if err != nil {
		return nil, http.StatusNotFound
	}
	var invites []database.Invites
	if err = cursor.All(context.TODO(), &invites); err != nil {
		return nil, http.StatusNotFound
	}
	return invites, http.StatusOK
}

func (m *Mongo) DeleteInvite(channel_id string, code string) int {
	id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err = m.db.Collection("invites").DeleteOne(context.TODO(), bson.M{"channel_id": id, "invite_code": code}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
