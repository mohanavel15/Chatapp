package restapi

import (
	"Chatapp/server/response"
	"net/http"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	RTDefault = iota
	RTFriend
	RTBlock
	RTInComing
	RTOutGoing
)

func GetRelationships(ctx *Context) {
	relationships := ctx.Db.GetRelationships(ctx.User.ID.Hex())

	var res_relationships []response.Relationship

	for _, relationship := range relationships {
		user, statusCode := ctx.Db.GetUser(relationship.ToUserID.Hex())
		if statusCode != http.StatusOK {
			continue
		}

		status := 0
		if relationship.Type == RTFriend {
			status = ctx.Conn.GetUserStatus(user.ID.Hex())
		}

		res_user := response.NewUser(user, status)
		res_relationships = append(res_relationships, response.NewRelationship(res_user, relationship.Type))
	}

	ctx.WriteJSON(res_relationships)
}

func GetRelationship(ctx *Context) {
	url_vars := mux.Vars(ctx.Req)
	rid := url_vars["rid"]

	relationship_id, err := primitive.ObjectIDFromHex(rid)
	if err != nil {
		ctx.Res.WriteHeader(http.StatusBadRequest)
		return
	}

	relationship, statusCode := ctx.Db.GetRelationship(ctx.User.ID.Hex(), relationship_id.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	user, statusCode := ctx.Db.GetUser(relationship.ToUserID.Hex())
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(http.StatusNotFound)
		return
	}

	status := 0
	if relationship.Type == 1 {
		status = ctx.Conn.GetUserStatus(user.ID.Hex())
	}

	res_user := response.NewUser(user, status)
	res_relationship := response.NewRelationship(res_user, relationship.Type)

	ctx.WriteJSON(res_relationship)
}

func ChangeRelationshipToDefault(ctx *Context) {
	url_vars := mux.Vars(ctx.Req)
	relationship_id := url_vars["rid"]

	relationship_user, statusCode := ctx.Db.GetUser(relationship_id)
	if statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}

	if _, statusCode := ctx.Db.UpdateRelationship(ctx.User.ID.Hex(), relationship_user.ID.Hex(), RTDefault); statusCode != http.StatusOK {
		ctx.Res.WriteHeader(statusCode)
		return
	}
	relationship_user_type := RTDefault
	if current, code := ctx.Db.GetRelationship(relationship_user.ID.Hex(), ctx.User.ID.Hex()); code != http.StatusOK || current.Type != RTBlock {
		if _, code = ctx.Db.UpdateRelationship(relationship_user.ID.Hex(), ctx.User.ID.Hex(), RTDefault); code != http.StatusOK {
			ctx.Res.WriteHeader(code)
			return
		}
	} else {
		relationship_user_type = RTBlock
	}

	res := response.NewRelationship(response.NewUser(relationship_user, ctx.Conn.GetUserStatus(relationship_user.ID.Hex())), 0)
	ctx.WriteJSON(res)
	status := 0
	if relationship_user_type == 1 {
		status = ctx.Conn.GetUserStatus(ctx.User.ID.Hex())
	}
	ctx.Conn.SendToUser(relationship_user.ID.Hex(), "RELATIONSHIP_MODIFY", response.NewRelationship(response.NewUser(&ctx.User, status), relationship_user_type))
}

func ChangeRelationshipToFriend(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	user, code := ctx.Db.GetUser(vars["rid"])
	if code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	incoming := RTInComing
	if current, status := ctx.Db.GetRelationship(user.ID.Hex(), ctx.User.ID.Hex()); status == http.StatusOK && (current.Type == RTFriend || current.Type == RTOutGoing) {
		incoming = RTFriend
	} else if status == http.StatusOK && current.Type == RTBlock {
		ctx.Res.WriteHeader(http.StatusBadRequest)
		return
	}
	outgoing := RTOutGoing
	if incoming == RTFriend {
		outgoing = RTFriend
	}
	if _, code = ctx.Db.UpdateRelationship(user.ID.Hex(), ctx.User.ID.Hex(), incoming); code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	if _, code = ctx.Db.UpdateRelationship(ctx.User.ID.Hex(), user.ID.Hex(), outgoing); code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	ctx.WriteJSON(response.NewRelationship(response.NewUser(user, ctx.Conn.GetUserStatus(user.ID.Hex())), outgoing))
	status := 0
	if incoming == RTFriend {
		status = ctx.Conn.GetUserStatus(ctx.User.ID.Hex())
	}
	ctx.Conn.SendToUser(user.ID.Hex(), "RELATIONSHIP_MODIFY", response.NewRelationship(response.NewUser(&ctx.User, status), incoming))
}

func ChangeRelationshipToBlock(ctx *Context) {
	vars := mux.Vars(ctx.Req)
	user, code := ctx.Db.GetUser(vars["rid"])
	if code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	if _, code = ctx.Db.UpdateRelationship(ctx.User.ID.Hex(), user.ID.Hex(), RTBlock); code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	reciprocal := RTDefault
	if current, status := ctx.Db.GetRelationship(user.ID.Hex(), ctx.User.ID.Hex()); status == http.StatusOK && current.Type == RTBlock {
		reciprocal = RTBlock
	} else if _, code = ctx.Db.UpdateRelationship(user.ID.Hex(), ctx.User.ID.Hex(), RTDefault); code != http.StatusOK {
		ctx.Res.WriteHeader(code)
		return
	}
	ctx.WriteJSON(response.NewRelationship(response.NewUser(user, 0), RTBlock))
	ctx.Conn.SendToUser(user.ID.Hex(), "RELATIONSHIP_MODIFY", response.NewRelationship(response.NewUser(&ctx.User, 0), reciprocal))
}
