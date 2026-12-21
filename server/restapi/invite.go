package restapi

import (
	"Chatapp/server/database"
	"Chatapp/server/response"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func JoinInvite(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	invite_code := vars["id"]

	invite, statusCode := ctx.Db.GetInvite(invite_code)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	channel, statusCode := ctx.Db.GetChannelWithoutUser(invite.ChannelID.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	for _, recipient := range channel.Recipients {
		if recipient == ctx.User.ID {
			ctx.Res.WriteHeader(http.StatusNotModified)
			return
		}
	}

	if ctx.Db.IsBanned(channel.ID.Hex(), ctx.User.ID.Hex()) {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}
	channel, statusCode = ctx.Db.JoinChannel(channel.ID.Hex(), ctx.User.ID.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	recipients := []response.User{}
	for _, recipient := range channel.Recipients {
		if channel.Type == 1 && recipient.Hex() == ctx.User.ID.Hex() {
			continue
		}
		recipient, _ := ctx.Db.GetUser(recipient.Hex())
		recipients = append(recipients, response.NewUser(recipient, ctx.Conn.GetUserStatus(recipient.ID.Hex())))
	}

	res_channel := response.NewChannel(channel, recipients)
	ctx.WriteJSON(res_channel)
	ctx.Conn.AddUserToChannel(ctx.User.ID.Hex(), channel.ID.Hex())
	ctx.Conn.BroadcastToChannel(res_channel.ID, "CHANNEL_MODIFY", res_channel)

	invite_join := fmt.Sprintf(INVITE_JOIN, ctx.User.Username)
	message, statusCode := ctx.Db.CreateMessage(invite_join, res_channel.ID, true, nil)

	if statusCode != http.StatusOK {
		return
	}

	res_message := response.NewMessage(message, response.User{})
	ctx.Conn.BroadcastToChannel(res_channel.ID, "MESSAGE_CREATE", res_message)
}

func GetInvites(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.OwnerID != ctx.User.ID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	items, statusCode := ctx.Db.GetInvites(channel_id)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	invites := []response.Invite{}
	for _, invite := range items {
		invite_obj := response.Invite{
			InviteCode: invite.InviteCode,
			CreatedAt:  invite.CreatedAt.String(),
		}
		invites = append(invites, invite_obj)
	}

	ctx.WriteJSON(invites)
}

func CreateInvite(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.OwnerID != ctx.User.ID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	invite := database.Invites{
		ID:         primitive.NewObjectID(),
		InviteCode: primitive.NewObjectID().Hex(),
		ChannelID:  channel.ID,
		AccountID:  ctx.User.ID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	statusCode = ctx.Db.CreateInvite(&invite)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	ctx.WriteJSON(response.Invite{
		InviteCode: invite.InviteCode,
		CreatedAt:  invite.CreatedAt.String(),
	})
}

func DeleteInvite(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	channel_id := vars["id"]
	invite_code := vars["iid"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.OwnerID != ctx.User.ID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	statusCode = ctx.Db.DeleteInvite(channel_id, invite_code)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	ctx.Res.WriteHeader(http.StatusOK)
}
