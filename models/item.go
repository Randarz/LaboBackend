package models

type Item struct {
	ID         int    `json:"id"`
	UserID     int    `json:"user_id"`
	Nama       string `json:"nama"`
	Tanggal    string `json:"tanggal"`
	Keterangan string `json:"keterangan"`
	UrlImg     string `json:"urlImg"`
}