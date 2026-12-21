package database

import (
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (db *Database) GetUser(id string) (*User, int) {
	var user User
	users := db.Mongo.Collection("users")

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

func (db *Database) GetUserByEmail(mail string) (*User, int) {
	var user User
	users := db.Mongo.Collection("users")

	err := users.FindOne(context.TODO(), bson.M{"email": mail}).Decode(&user)
	if err != nil {
		return nil, http.StatusNotFound
	}

	return &user, http.StatusOK
}

func (db *Database) UpdateAvatar(user_id string, avatar Avatar) int {
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := db.Mongo.Collection("users").UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"avatar": avatar}}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (db *Database) UpdatePassword(user_id string, password []byte) int {
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return http.StatusBadRequest
	}
	if _, err := db.Mongo.Collection("users").UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"password": password}}); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (db *Database) ChangePassword(user_id string, password []byte) int {
	return db.UpdatePassword(user_id, password)
}

func (db *Database) RegisterUser(user *User) int {
	users := db.Mongo.Collection("users")
	if users.FindOne(context.TODO(), bson.M{"email": user.Email}).Err() == nil || users.FindOne(context.TODO(), bson.M{"username": user.Username}).Err() == nil {
		return http.StatusConflict
	}
	if _, err := users.InsertOne(context.TODO(), user); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func (db *Database) GetUserByUsername(username string) (*User, int) {
	var user User
	if err := db.Mongo.Collection("users").FindOne(context.TODO(), bson.M{"username": username}).Decode(&user); err != nil {
		return nil, http.StatusNotFound
	}
	return &user, http.StatusOK
}

func (db *Database) Logout(user_id string) {
	user_object_id, _ := primitive.ObjectIDFromHex(user_id)

	users := db.Mongo.Collection("users")
	users.UpdateOne(context.TODO(), bson.M{"_id": user_object_id}, bson.M{"$set": bson.M{"last_logout": time.Now().Unix()}})
}
