package main

import (
	"log"
	"net/http"

	"golang-backend/config"
	"golang-backend/handlers"
	"golang-backend/middlewares"
)

func main() {
	config.ConnectDB()

	//LOGIN
	http.HandleFunc("/login", handlers.LoginHandler)
	// TOKENIZED
	http.HandleFunc("/profile", middlewares.AuthMiddleware(handlers.ProfileHandler))
	// UPDATE PROFILE IMAGE
	http.HandleFunc("/profile/upload", middlewares.AuthMiddleware(handlers.UpdateProfileImage))
	// POST
	http.HandleFunc("/items", middlewares.AuthMiddleware(handlers.CreateItemHandler)) 
	// GET
	http.HandleFunc("/items/list", middlewares.AuthMiddleware(handlers.GetItemsHandler)) 
	// serve file uploads lewat /items/
	http.Handle("/items/", http.StripPrefix("/items/", http.FileServer(http.Dir("uploads"))))
	// ADMIN
	http.HandleFunc("/admin/users", middlewares.AuthMiddleware(middlewares.AdminOnly(handlers.GetUsers)))
	http.HandleFunc("/admin/create", middlewares.AuthMiddleware(middlewares.AdminOnly(handlers.CreateUser)))
	http.HandleFunc("/admin/delete", middlewares.AuthMiddleware(middlewares.AdminOnly(handlers.DeleteUser)))
	
	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}