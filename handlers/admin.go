package handlers

import (
	"encoding/json"
	"net/http"

	"golang-backend/config"
	"golang-backend/utils"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	if req.Username == "" || req.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// 🔥 auto hash
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	_, err = config.DB.Exec(
		`INSERT INTO users(username, password, role, profile_img)
		 VALUES($1,$2,'user','default.jpg')`,
		req.Username, hashed,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "user created",
	})
}

func GetUsers(w http.ResponseWriter, r *http.Request) {

	rows, _ := config.DB.Query(
		"SELECT id, username, role, profile_img FROM users",
	)
	defer rows.Close()

	var users []map[string]interface{}

	for rows.Next() {
		var id int
		var username, role, profile string

		rows.Scan(&id, &username, &role, &profile)

		users = append(users, map[string]interface{}{
			"id":         id,
			"username":   username,
			"role":       role,
			"profileImg": profile,
		})
	}

	json.NewEncoder(w).Encode(users)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	_, err := config.DB.Exec(
		"DELETE FROM users WHERE id=$1",
		id,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "user deleted",
	})
}