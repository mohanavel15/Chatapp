package mongo

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Mongo struct {
	db *mongo.Database
}

func NewMongo(MONGO_URI string, MONGO_DATABASE string) *Mongo {
	clientOptions := options.Client().ApplyURI(MONGO_URI)
	client, err := mongo.Connect(context.TODO(), clientOptions)

	if err != nil {
		log.Fatalf("Failed to connect database: %s", err)
	} else {
		log.Println("Successfully connected database")
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatalf("Failed to ping database: %s", err)
	}

	db := client.Database(MONGO_DATABASE)
	return &Mongo{
		db: db,
	}
}

func (m *Mongo) GetDb() *mongo.Database {
	log.Println("THIS IS A TEMP FIX UDATE LATER!!! mongo.go:GetDb")
	return m.db
}
