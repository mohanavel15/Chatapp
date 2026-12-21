package main

import (
	"Chatapp/server/database"
	"Chatapp/server/restapi"
	"Chatapp/server/utils"
	"net/http"
)

type IDBFunction func(w http.ResponseWriter, r *http.Request, db database.Database)
type AuthFunction func(ctx *restapi.Context)

func IncludeDB(function IDBFunction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		function(w, r, db)
	}
}

func Authenticated(function AuthFunction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("access_token")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		is_valid, user := utils.ValidateAccessToken(cookie.Value, db.GetDb())

		if !is_valid {
			w.WriteHeader(http.StatusUnauthorized)
			http.SetCookie(w, &http.Cookie{
				Name:     "access_token",
				Value:    "",
				Path:     "/",
				HttpOnly: true,
				MaxAge:   -1,
			})
			return
		}

		ctx := restapi.Context{
			Res:  w,
			Req:  r,
			Db:   db,
			User: user,
			Conn: conns,
		}

		function(&ctx)
	}
}
