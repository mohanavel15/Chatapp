package database

import (
	"context"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (db *Database) GetRelationship(from_user_id string, to_user_id string) (*Relationship, int) {
	from_user_object_id, err := primitive.ObjectIDFromHex(from_user_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	to_user_object_id, err := primitive.ObjectIDFromHex(to_user_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	relationshipsCollection := db.Mongo.Collection("relationships")

	var relationship Relationship
	err = relationshipsCollection.FindOne(context.TODO(), bson.M{"from_user_id": from_user_object_id, "to_user_id": to_user_object_id}).Decode(&relationship)
	if err != nil {
		return nil, http.StatusNotFound
	}

	return &relationship, http.StatusOK
}

func (db *Database) GetRelationships(user_id string) []Relationship {
	user_object_id, err := primitive.ObjectIDFromHex(user_id)
	if err != nil {
		return []Relationship{}
	}
	relationshipsCollection := db.Mongo.Collection("relationships")

	cursor, err := relationshipsCollection.Find(context.TODO(), bson.M{"from_user_id": user_object_id})
	if err != nil {
		return []Relationship{}
	}

	var relationships []Relationship

	for cursor.Next(context.TODO()) {
		var relationship Relationship
		cursor.Decode(&relationship)

		relationships = append(relationships, relationship)
	}

	return relationships
}

func (db *Database) UpdateRelationship(from_user_id string, to_user_id string, relationship_type int) (*Relationship, int) {
	from_user_object_id, err := primitive.ObjectIDFromHex(from_user_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	to_user_object_id, err := primitive.ObjectIDFromHex(to_user_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	relationshipsCollection := db.Mongo.Collection("relationships")
	var relationship Relationship
	err = relationshipsCollection.FindOne(context.TODO(), bson.M{"from_user_id": from_user_object_id, "to_user_id": to_user_object_id}).Decode(&relationship)
	if err != nil {
		relationship = Relationship{ID: primitive.NewObjectID(), FromUserID: from_user_object_id, ToUserID: to_user_object_id, Type: relationship_type}
		if _, err = relationshipsCollection.InsertOne(context.TODO(), relationship); err != nil {
			return nil, http.StatusInternalServerError
		}
		return &relationship, http.StatusOK
	}
	if _, err = relationshipsCollection.UpdateByID(context.TODO(), relationship.ID, bson.M{"$set": bson.M{"type": relationship_type}}); err != nil {
		return nil, http.StatusInternalServerError
	}
	relationship.Type = relationship_type
	return &relationship, http.StatusOK
}
