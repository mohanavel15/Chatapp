package restapi

import (
	"Chatapp/server/response"
	"net/http"

	"github.com/gorilla/mux"
)

func GetAllBans(ctx *Context) {
	url_vars := mux.Vars(ctx.Req)
	channel_id := url_vars["id"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.Type != 2 || ctx.User.ID != channel.OwnerID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	bans, statusCode := ctx.Db.GetBans(channel_id)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	res_bans := []response.Ban{}

	for _, ban := range bans {

		BannedBy, statusCode := ctx.Db.GetUser(ban.BannedBy.Hex())
		if statusCode != http.StatusOK {
			continue
		}

		BannedUser, statusCode := ctx.Db.GetUser(ban.BannedUser.Hex())
		if statusCode != http.StatusOK {
			continue
		}

		res_bans = append(res_bans, response.NewBan(response.NewUser(BannedBy, 0), response.NewUser(BannedUser, 0), ban.ChannelID.Hex(), &ban))
	}

	ctx.WriteJSON(res_bans)
}

func GetBan(ctx *Context) {
	url_vars := mux.Vars(ctx.Req)
	channel_id := url_vars["id"]
	ban_id := url_vars["bid"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.Type != 2 || ctx.User.ID != channel.OwnerID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	ban, statusCode := ctx.Db.GetBan(channel_id, ban_id)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	BannedBy, statusCode := ctx.Db.GetUser(ban.BannedBy.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	BannedUser, statusCode := ctx.Db.GetUser(ban.BannedUser.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	res_ban := response.NewBan(response.NewUser(BannedBy, 0), response.NewUser(BannedUser, 0), channel_id, ban)
	ctx.WriteJSON(res_ban)
}

func DeleteBan(ctx *Context) {
	url_vars := mux.Vars(ctx.Req)
	channel_id := url_vars["id"]
	ban_id := url_vars["bid"]

	channel, statusCode := ctx.Db.GetChannel(channel_id, &ctx.User)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if channel.Type != 2 || ctx.User.ID != channel.OwnerID {
		ctx.Res.WriteHeader(http.StatusForbidden)
		return
	}

	statusCode = ctx.Db.DeleteBan(channel_id, ban_id)

	ctx.Res.WriteHeader(statusCode)
}
