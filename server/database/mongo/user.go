package mongo

import (
	"Chatapp/server/database"
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (m *Mongo) GetUser(id string) (*database.User, int) {
	var user database.User
	users := m.db.Collection("users")

	object_id, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, http.StatusBadRequest
	}

	err = users.FindOne(context.TODO(), bson.M{"_id": object_id}).Decode(&user)
	if err != nil {
		return nil, http.StatusNotFound
	}

	return &user, http.StatusOK
}

func (m *Mongo) GetUserByEmail(mail string) (*database.User, int) {
	var user database.User
	users := m.db.Collection("users")

	err := users.FindOne(context.TODO(), bson.M{"email": mail}).Decode(&user)
	if err != nil {
		return nil, http.StatusNotFound
	}

	return &user, http.StatusOK
}

func (m *Mongo) UpdateAvatar(user_id string, avatar database.Avatar) int {
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := m.db.Collection("users").UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"avatar": avatar}}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) ChangePassword(user_id string, password []byte) int {
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := m.db.Collection("users").UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"password": password}}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) RegisterUser(user *database.User) int {
	users := m.db.Collection("users")
	if users.FindOne(context.TODO(), bson.M{"email": user.Email}).Err() == nil || users.FindOne(context.TODO(), bson.M{"username": user.Username}).Err() == nil {
		return http.StatusConflict
	}
	if _, err := users.InsertOne(context.TODO(), user); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (m *Mongo) GetUserByUsername(username string) (*database.User, int) {
	var user database.User
	if err := m.db.Collection("users").FindOne(context.TODO(), bson.M{"username": username}).Decode(&user); err != nil {
		return nil, http.StatusNotFound
	}
	return &user, http.StatusOK
}

func (m *Mongo) Logout(user_id string) {
	user_object_id, _ := primitive.ObjectIDFromHex(user_id)

	users := m.db.Collection("users")
	users.UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"last_logout": time.Now().Unix()}})
}
