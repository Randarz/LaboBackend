package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang-backend/config"
	"golang-backend/models"
)

func CreateItemHandler(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Header.Get("user_id")
	if userIDStr == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "unauthorized",
		})
		return
	}

	userID, _ := strconv.Atoi(userIDStr)

	nama := r.FormValue("nama")
	tanggal := r.FormValue("tanggal")
	keterangan := r.FormValue("keterangan")

	if nama == "" || tanggal == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "nama & tanggal required",
		})
		return
	}

	file, handler, err := r.FormFile("image")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "image required",
		})
		return
	}
	defer file.Close()

	cleanName := strings.ReplaceAll(handler.Filename, " ", "_")
	filename := strconv.FormatInt(time.Now().Unix(), 10) + "_" + cleanName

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
	var id int
	err = config.DB.QueryRow(
		`INSERT INTO items(user_id, nama, tanggal, keterangan, url_img)
		 VALUES($1,$2,$3,$4,$5) RETURNING id`,
		userID, nama, tanggal, keterangan, filename,
	).Scan(&id)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	imageURL := "http://localhost:8080/items/" + filename

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         id,
		"user_id":    userID,
		"nama":       nama,
		"tanggal":    tanggal,
		"keterangan": keterangan,
		"urlImg":     imageURL,
	})
}

func GetItemsHandler(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Header.Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	rows, err := config.DB.Query(
		"SELECT id, user_id, nama, tanggal, keterangan, url_img FROM items WHERE user_id=$1",
		userID,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.Item

	for rows.Next() {
		var item models.Item

		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Nama,
			&item.Tanggal,
			&item.Keterangan,
			&item.UrlImg,
		)
		if err != nil {
			continue
		}

		item.UrlImg = "http://localhost:8080/items/" + item.UrlImg

		items = append(items, item)
	}

	json.NewEncoder(w).Encode(items)
}