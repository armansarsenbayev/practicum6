package models

import "time"

type FavoriteBook struct {
	UserID    uint      `json:"user_id" gorm:"primaryKey;autoIncrement:false"`
	BookID    uint      `json:"book_id" gorm:"primaryKey;autoIncrement:false"`
	CreatedAt time.Time `json:"created_at"`
}
