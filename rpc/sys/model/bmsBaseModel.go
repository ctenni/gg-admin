package model

import (
	"database/sql"
	"time"
)

type BmsBaseModel struct {
	ID        int64 `json:"id" gorm:"primaryKey;comment:主键ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt sql.NullTime `gorm:"index"`
}
