package restapi

import (
	"Chatapp/server/database"
	"Chatapp/server/mail"
	"Chatapp/server/request"
	"Chatapp/server/utils"
	"log"
	"os"
	"time"

	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request, db database.DatabaseI) {
	var request request.Signup
	_ = json.NewDecoder(r.Body).Decode(&request)

	username := strings.ToLower(strings.TrimSpace(request.Username))
	password := strings.TrimSpace(request.Password)
	email := strings.ToLower(strings.TrimSpace(request.Email))

	if username == "" || password == "" || email == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Username, Email or Password can't be empty"))
		return
	}

	if strings.Contains(username, " ") || strings.Contains(email, " ") {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Username or Email can't have spaces"))
		return
	}

	if len(username) < 3 || len(username) > 20 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Username must be between 3 and 20 characters"))
		return
	}

	email_regex := regexp.MustCompile(`[a-zA-Z0-9.!#$%&'*+/=?^_{|}~-]+@[a-zA-Z0-9]+(?:\.[a-zA-Z0-9-]+)*$`)
	if !email_regex.MatchString(email) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid Email"))
		return
	}

	var err error

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password Hashing Failed :", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Something went Wrong"))
		return
	}

	new_account := database.User{
		ID:         primitive.NewObjectID(),
		Username:   username,
		Email:      email,
		Password:   hashedPassword,
		CreatedAt:  time.Now().Unix(),
		LastLogout: 0,
	}

	statusCode := db.RegisterUser(&new_account)
	if statusCode == http.StatusConflict {
		statusCode = http.StatusBadRequest
	}
	w.WriteHeader(statusCode)
}

func Login(w http.ResponseWriter, r *http.Request, db database.DatabaseI) {

	var request request.Signin
	_ = json.NewDecoder(r.Body).Decode(&request)

	username := strings.ToLower(strings.TrimSpace(request.Username))
	password := strings.TrimSpace(request.Password)

	if username == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Username or Password can't be empty"))
		return
	}

	if strings.Contains(username, " ") {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Username can't have spaces"))
		return
	}

	user, statusCode := db.GetUserByUsername(username)
	if statusCode != http.StatusOK {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid username or password"))
		return
	}

	err := bcrypt.CompareHashAndPassword(user.Password, []byte(request.Password))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid username or password"))
		return
	}

	accessToken, err := utils.GenerateJWT(user.ID.Hex(), "auth")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Failed to generate access token"))
		return
	}

	cookie := http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		Expires:  time.Now().Add(time.Hour * 24 * 365 * 100),
		HttpOnly: true,
	}
	http.SetCookie(w, &cookie)
}

func Logout(ctx *Context) {
	ctx.Db.Logout(ctx.User.ID.Hex())
	http.SetCookie(ctx.Res, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

func ChangePassword(ctx *Context) {
	var request request.ChangePassword
	_ = json.NewDecoder(ctx.Req.Body).Decode(&request)

	currentPassword := strings.TrimSpace(request.CurrentPassword)
	newPassword := strings.TrimSpace(request.NewPassword)

	if currentPassword == "" || newPassword == "" {
		ctx.Res.WriteHeader(http.StatusBadRequest)
		return
	}

	err := bcrypt.CompareHashAndPassword(ctx.User.Password, []byte(request.CurrentPassword))
	if err != nil {
		ctx.Res.WriteHeader(http.StatusBadRequest)
		ctx.Res.Write([]byte("Invalid password"))
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password Hashing Failed :", err.Error())
		ctx.Res.WriteHeader(http.StatusInternalServerError)
		ctx.Res.Write([]byte("Something went Wrong"))
		return
	}

	statusCode := ctx.Db.ChangePassword(ctx.User.ID.Hex(), hashedPassword)
	ctx.Res.WriteHeader(statusCode)
}

var (
	TLS         = os.Getenv("TLS")
	PUBLIC_HOST = os.Getenv("PUBLIC_HOST")
	URL         = fmt.Sprintf("http%s://%s", TLS, PUBLIC_HOST)
)

func ForgotPassword(w http.ResponseWriter, r *http.Request, db database.DatabaseI) {
	var request request.ForgotPassword
	_ = json.NewDecoder(r.Body).Decode(&request)

	user, err := db.GetUserByEmail(request.Email)
	if err != http.StatusOK {
		w.WriteHeader(err)
		return
	}

	token, tokerr := utils.GenerateJWT(user.ID.Hex(), "reset")
	if tokerr != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatalln("Failed to generate token")
		return
	}

	body := `Reset Password
Click the link below to reset your password
Note The link will expire in 30 minutes
` + URL + `/auth/resetpassword?token=` + token

	go mail.SendMail(user.Email, "Password Reset", body)
	w.WriteHeader(http.StatusOK)
}

func ResetPassword(w http.ResponseWriter, r *http.Request, db database.DatabaseI) {
	var request request.ResetPassword
	_ = json.NewDecoder(r.Body).Decode(&request)

	claims, err := utils.ValidateJWT(request.Token)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if claims["use"] != "reset" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	user, statusCode := db.GetUser(fmt.Sprint(claims["id"]))
	if statusCode != http.StatusOK {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	issuedAt, _ := claims["iat"].(float64)
	if user.LastLogout >= int64(issuedAt) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password Hashing Failed :", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Something went Wrong"))
	}

	w.WriteHeader(db.ChangePassword(user.ID.Hex(), hashedPassword))
}
