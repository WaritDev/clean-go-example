package models

type Schedule struct {
	ID        int    `json:"id" db:"id"`
	Title     string `json:"title" db:"title"`
	Time      string `json:"time" db:"time"`
	Status    string `json:"status" db:"status"`
	CreatedAt string `json:"created_at" db:"created_at"`
	UpdatedAt string `json:"updated_at" db:"updated_at"`
}
