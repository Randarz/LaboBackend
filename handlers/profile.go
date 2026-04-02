package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"os"
	"path/filepath"
	"time"
	"golang-backend/config"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Header.Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	var username, profileImg, role string

	err := config.DB.QueryRow(
		"SELECT username, profile_img, role FROM users WHERE id=$1",
		userID,
	).Scan(&username, &profileImg, &role)

	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "user not found",
		})
		return
	}

	// 🔥 ubah jadi URL
	imageURL := "http://localhost:8080/items/" + profileImg

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         userID,
		"username":   username,
		"role":       role,
		"profileImg": imageURL,
	})
}

func UpdateProfileImage(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Header.Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	file, handler, err := r.FormFile("image")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "image required",
		})
		return
	}
	defer file.Close()

	// 🔥 rename file
	filename := strconv.FormatInt(time.Now().Unix(), 10) + "_" + handler.Filename
	path := filepath.Join("uploads", filename)

	dst, err := os.Create(path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = dst.ReadFrom(file)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// simpan ke DB
	_, err = config.DB.Exec(
		"UPDATE users SET profile_img=$1 WHERE id=$2",
		filename, userID,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	imageURL := "http://localhost:8080/items/" + filename

	json.NewEncoder(w).Encode(map[string]string{
		"message": "profile updated",
		"profileImg": imageURL,
	})
}