package model

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	// sebenarnya ga perlu autoIncrement kalau pakai primaryKey + tipe data int
	ID          int64          `gorm:"column:id;primaryKey;autoIncrement"`
	UserID      string         `gorm:"column:user_id"`
	Title       string         `gorm:"column:title"`
	Description string         `gorm:"column:description"`
	CreatedAt   time.Time      `gorm:"column:created_at;<-:create;autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (t *Todo) TableName() string {
	return "todos"
}
