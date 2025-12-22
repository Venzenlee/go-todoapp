package models

import (
	"time"
)

type Task struct {
	TaskID    uint      `gorm:"primaryKey" json:"task_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	TaskName  string    `gorm:"size:255;not null" json:"task_name"`
	Done      bool      `gorm:"default:false" json:"done"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}
