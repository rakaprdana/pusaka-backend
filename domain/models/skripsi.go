package models

import (
	"time"

	"github.com/google/uuid"
)

type Skripsi struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	UUID      uuid.UUID `gorm:"type:uuid;not null"`
	Category  string    `gorm:"type:varchar(10);not null"`
	NIM       string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_skripsi_nim,where:is_deleted = false"`
	Author    string    `gorm:"type:varchar(100);not null"`
	Title     string    `gorm:"type:varchar(150);not null;uniqueIndex:idx_skripsi_title,where:is_deleted = false"`
	Abstract  string    `gorm:"type:text;not null"`
	Location  Location  `gorm:"embedded"`
	CreatedAt *time.Time
	UpdatedAt *time.Time
	DeletedAt *time.Time
	IsDeleted bool `gorm:"type:bool"`
}
