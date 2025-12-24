package models

import (
	"time"
)

type User struct {
	UserID    uint      `gorm:"primaryKey" json:"user_id"`
	Username  string    `gorm:"size:100;not null" json:"username"`
	Email     string    `gorm:"unique;not null" json:"email"`
	Password  string    `gorm:"column" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
    Role     string     `gorm:"default:'user'" json:"role"`
}
