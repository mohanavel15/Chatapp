package restapi

import (
	"Chatapp/server/database"
	"Chatapp/server/response"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetPins(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]

	pinned_messages, statusCode := ctx.Db.GetPins(channel_id)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	messages_res := []response.Message{}
	for _, message := range pinned_messages {
		message, _, statusCode := ctx.Db.GetMessage(message.MessageID.Hex(), message.ChannelID.Hex(), &ctx.User)
		if statusCode != http.StatusOK {
			continue
		}

		author, statstatusCode := ctx.Db.GetUser(message.AccountID.Hex())
		if statstatusCode != http.StatusOK {
			continue
		}

		res_author := response.NewUser(author, 0)
		messages_res = append(messages_res, response.NewMessage(message, res_author))
	}

	ctx.WriteJSON(messages_res)
}

func PinMsg(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]
	message_id := vars["mid"]

	message, _, statusCode := ctx.Db.GetMessage(message_id, channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if ctx.Db.IsPinned(message.ChannelID.Hex(), message.ID.Hex()) {
		ctx.Res.WriteHeader(http.StatusNotModified)
		return
	}

	pin := database.Pins{
		ID:        primitive.NewObjectID(),
		ChannelID: message.ChannelID,
		MessageID: message.ID,
		CreatedAt: time.Now().Unix(),
	}

	statusCode = ctx.Db.CreatePin(&pin)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	author, statusCode := ctx.Db.GetUser(message.AccountID.Hex())
	if statusCode != http.StatusOK {
		return
	}

	author_res := response.NewUser(author, 0)
	res := response.NewMessage(message, author_res)

	ctx.WriteJSON(res)
	ctx.Conn.BroadcastToChannel(channel_id, "MESSAGE_PINNED", res)
}

func UnpinMsg(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]
	message_id := vars["mid"]

	message, _, statusCode := ctx.Db.GetMessage(message_id, channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if !ctx.Db.IsPinned(message.ChannelID.Hex(), message.ID.Hex()) {
		ctx.Res.WriteHeader(http.StatusNotModified)
		return
	}

	statusCode = ctx.Db.DeletePin(message.ChannelID.Hex(), message.ID.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	author, statusCode := ctx.Db.GetUser(message.AccountID.Hex())
	if statusCode != http.StatusOK {
		return
	}

	author_res := response.NewUser(author, 0)
	res := response.NewMessage(message, author_res)

	ctx.WriteJSON(res)
	ctx.Conn.BroadcastToChannel(channel_id, "MESSAGE_UNPINNED", res)
}
