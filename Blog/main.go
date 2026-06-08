package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middleware"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// connect to database
	database.InitDB()

	//routes
	r := mux.NewRouter()

	//public routes
	r.HandleFunc("/register", handlers.RegisterUser).Methods("POST")
	r.HandleFunc("/login", handlers.Login).Methods("POST")
	r.HandleFunc("/posts", handlers.GetAllPost).Methods("GET")
	r.HandleFunc("/post/{id}", handlers.GetPostByID).Methods("GET")

	//protected routes
	protectedRouted := r.PathPrefix("/").Subrouter()
	protectedRouted.Use(middleware.AuthMiddleware)
	protectedRouted.HandleFunc("/create", handlers.CreatePost).Methods("POST")
	

	//start the server
	fmt.Println("server is starting")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
