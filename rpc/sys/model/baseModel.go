package model

import (
	"gorm.io/gorm"
	"time"
)

type BaseModel struct {
	ID        int64 `json:"id" gorm:"primaryKey;comment:主键ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
type BaseTenantModel struct {
	BaseModel
	TenantID int64 `json:"tenantId" gorm:";comment:用户所属租户id"`
}
