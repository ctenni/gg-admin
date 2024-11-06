package model

import (
	"gorm.io/gorm"
	"time"
)

type GGABaseModel struct {
	ID        int64 `json:"id" gorm:"primaryKey;comment:主键ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
