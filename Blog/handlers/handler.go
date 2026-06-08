package handlers

import (
	"blogAPI/database"
	"blogAPI/middleware"
	"blogAPI/models"
	"blogAPI/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	// collect registration details
	var request models.User
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// check if the user already exists
	var user models.User
	err = database.Db.Where("email = ?", request.Email).First(&user).Error
	// if error is zero, it means we found someone(that is the error)
	if err == nil {
		http.Error(w, "user already exists", http.StatusBadRequest)
		return
	}

	// if len(request.Password) < 8 {

	// }

	// hash password
	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		http.Error(w, "unable to hash password", http.StatusInternalServerError)
		return
	}

	request.Password = hashedPassword

	// add the user into the db
	err = database.Db.Create(&request).Error
	if err != nil {
		http.Error(w, "unable to create user", http.StatusInternalServerError)
		return
	}

	// send response back to the client
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "user created successfully")
}

func Login(w http.ResponseWriter, r *http.Request) {
	// ready to receive and decode login details(requestbody)
	var loginRequest models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// check if the user exists
	var user models.User
	err = database.Db.Where("email = ?", loginRequest.Email).First(&user).Error
	if err != nil {
		http.Error(w, "this user does not exist", http.StatusBadRequest)
		return
	}

	// check if the users password matches what we have in our db
	err = utils.ComparePasswords(loginRequest.Password, user.Password)
	if err != nil {
		http.Error(w, "invalid password", http.StatusBadRequest)
		return
	}

	// convert from unit -> int -> string
	idStr := strconv.Itoa(int(user.ID))

	// generate a token
	token, err := middleware.GenerateJWT(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// send a response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(token)

}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	// decode the request body
	var post models.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// get the userID from the token
	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	post.UserID = userID

	err = database.Db.Create(&post).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "post created successfully")
}

func GetAllPost(w http.ResponseWriter, r *http.Request) {
	var posts []models.Post
	err := database.Db.Find(&posts).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(posts)
}

func GetPostByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "missing ID", http.StatusBadRequest)
		return
	}
	// localhost:8080 / getpost / {id}
	//		0				1		2
	idStr := parts[2]

	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "missing post ID", http.StatusBadRequest)
		return
	}

	var post models.Post
	err = database.Db.Where("id = ?", uint(idInt)).First(&post).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}
