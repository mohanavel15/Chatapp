package mongo

import (
	"Chatapp/server/database"
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (m *Mongo) CreateMessage(content string, channel_id string, system_message bool, user *database.User) (*database.Message, int) {
	var channel *database.Channel
	var statusCode int

	if system_message {
		channel, statusCode = m.GetChannelWithoutUser(channel_id)
	} else {
		channel, statusCode = m.GetChannel(channel_id, user)
	}

	if statusCode != http.StatusOK {
		return nil, statusCode
	}

	if channel.Type == 1 {
		for _, recipient := range channel.Recipients {
			if recipient.Hex() == user.ID.Hex() {
				continue
			}

			relationship1, statusCode := m.GetRelationship(recipient.Hex(), user.ID.Hex())
			if statusCode == http.StatusNotFound {
				continue
			}
			if relationship1.Type == 2 {
				return nil, http.StatusForbidden
			}

			relationship2, statusCode := m.GetRelationship(user.ID.Hex(), recipient.Hex())
			if statusCode == http.StatusNotFound {
				continue
			}
			if relationship2.Type == 2 {
				return nil, http.StatusForbidden
			}
		}
	}

	messages := m.db.Collection("messages")

	new_message := database.Message{
		ID:            primitive.NewObjectID(),
		Content:       content,
		ChannelID:     channel.ID,
		SystemMessage: system_message,
		CreatedAt:     time.Now().Unix(),
		UpdatedAt:     time.Now().Unix(),
	}

	if !system_message {
		new_message.AccountID = user.ID
	}

	_, err := messages.InsertOne(context.TODO(), new_message)
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	return &new_message, http.StatusOK
}

func (m *Mongo) EditMessage(id string, channel_id string, content string, user *database.User) (*database.Message, int) {
	message, _, statusCode := m.GetMessage(id, channel_id, user)
	if statusCode != http.StatusOK {
		return nil, statusCode
	}

	if message.AccountID != user.ID {
		return nil, http.StatusForbidden
	}

	messages := m.db.Collection("messages")
	_, err := messages.UpdateOne(context.TODO(), bson.M{"_id": message.ID}, bson.M{"$set": bson.M{"content": content, "updated_at": time.Now().Unix()}})
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	message.Content = content
	message.UpdatedAt = time.Now().Unix()

	return message, http.StatusOK
}

func (m *Mongo) DeleteMessage(id string, channel_id string, user *database.User) (*database.Message, int) {
	message, channel, statusCode := m.GetMessage(id, channel_id, user)
	if statusCode != http.StatusOK {
		return nil, statusCode
	}

	if channel.Type == 1 && message.AccountID != user.ID {
		return nil, http.StatusForbidden
	}

	if channel.Type == 2 && message.AccountID != user.ID && channel.OwnerID != user.ID {
		return nil, http.StatusForbidden
	}

	messages := m.db.Collection("messages")
	_, err := messages.DeleteOne(context.TODO(), bson.M{"_id": message.ID})
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	return message, http.StatusOK
}

func (m *Mongo) GetMessage(id string, channel_id string, user *database.User) (*database.Message, *database.Channel, int) {
	object_id, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, nil, http.StatusBadRequest
	}

	channel, statusCode := m.GetChannel(channel_id, user)
	if statusCode != http.StatusOK {
		return nil, nil, statusCode
	}

	messages := m.db.Collection("messages")

	var message database.Message
	err = messages.FindOne(context.TODO(), bson.M{"_id": object_id}).Decode(&message)
	if err != nil {
		return nil, nil, http.StatusNotFound
	}

	return &message, channel, http.StatusOK
}

func (m *Mongo) GetMessages(channel_id string, limit int64, offset int64, user *database.User) ([]database.Message, int) {
	channel, statusCode := m.GetChannel(channel_id, user)
	if statusCode != http.StatusOK {
		return nil, statusCode
	}

	messages := m.db.Collection("messages")
	cur, err := messages.Find(context.TODO(), bson.M{"channel_id": channel.ID}, options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit).SetSkip(offset))
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	var messages_list []database.Message
	err = cur.All(context.TODO(), &messages_list)
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	return messages_list, http.StatusOK
}

func (m *Mongo) AddAttachmentsToMessage(message_id string, attachments []database.Attachment) int {
	object_id, err := primitive.ObjectIDFromHex(message_id)
	if err != nil {
		return http.StatusBadRequest
	}

	messageCollection := m.db.Collection("messages")
	_, err = messageCollection.UpdateOne(context.TODO(), bson.M{"_id": object_id}, bson.M{"$set": bson.M{"attachments": attachments}})

	if err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}

func (m *Mongo) GetAttachmentMessage(channel_id string, message_id string) (*database.Message, int) {
	channel_object_id, err := primitive.ObjectIDFromHex(channel_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	message_object_id, err := primitive.ObjectIDFromHex(message_id)
	if err != nil {
		return nil, http.StatusBadRequest
	}
	var msg database.Message
	if err = m.db.Collection("messages").FindOne(context.TODO(), bson.M{"_id": message_object_id, "channel_id": channel_object_id}).Decode(&msg); err != nil {
		return nil, http.StatusNotFound
	}
	return &msg, http.StatusOK
}
