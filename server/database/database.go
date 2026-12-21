package database

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Database struct {
	Mongo *mongo.Database
}

func NewDatabase(MONGO_URI string, MONGO_DATABASE string) *Database {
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
	return &Database{
		Mongo: db,
	}
}

type DatabaseI interface {
	// Messages
	CreateMessage(content string, channel_id string, system_message bool, user *User) (*Message, int)
	EditMessage(id string, channel_id string, content string, user *User) (*Message, int)
	DeleteMessage(id string, channel_id string, user *User) (*Message, int)
	GetMessage(id string, channel_id string, user *User) (*Message, *Channel, int)
	GetMessages(channel_id string, limit int64, offset int64, user *User) ([]Message, int)
	GetAttachmentMessage(channel_id string, message_id string) (*Message, int)
	AddAttachmentsToMessage(message_id string, attachments []Attachment) int

	// Channels
	CreateChannel(name string, icon string, recipient_id string, user *User) (*Channel, int)
	ModifyChannel(id string, name string, icon string, user *User) (*Channel, int)
	DeleteChannel(id string, user *User) (*Channel, int)
	GetChannel(id string, user *User) (*Channel, int)
	GetChannelWithoutUser(id string) (*Channel, int)
	GetChannels(user *User) []Channel
	JoinChannel(channel_id string, user_id string) (*Channel, int)
	AddRecipient(channel_id string, user_id string) (*Channel, int)
	RemoveRecipient(channel_id string, user_id string) (*Channel, int)

	// Bans
	GetBans(channel_id string) ([]Ban, int)
	GetBan(channel_id string, ban_id string) (*Ban, int)
	DeleteBan(channel_id string, ban_id string) int
	CreateBan(ban *Ban) int
	IsBanned(channel_id string, user_id string) bool

	// Invites
	GetInvite(code string) (*Invites, int)
	CreateInvite(invite *Invites) int
	GetInvites(channel_id string) ([]Invites, int)
	DeleteInvite(channel_id string, code string) int

	// Pins
	GetPins(channel_id string) ([]Pins, int)
	IsPinned(channel_id string, message_id string) bool
	CreatePin(pin *Pins) int
	DeletePin(channel_id string, message_id string) int

	// User
	GetUser(id string) (*User, int)
	GetUserByEmail(mail string) (*User, int)
	UpdateAvatar(user_id string, avatar Avatar) int
	UpdatePassword(user_id string, password []byte) int

	// Auth
	RegisterUser(user *User) int
	GetUserByUsername(username string) (*User, int)
	ChangePassword(user_id string, password []byte) int
	Logout(user_id string)

	// Relationship
	GetRelationship(from_user_id string, to_user_id string) (*Relationship, int)
	GetRelationships(user_id string) []Relationship
	UpdateRelationship(from_user_id string, to_user_id string, relationship_type int) (*Relationship, int)
}
