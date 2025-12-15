package model

import (
	"time"
	"gorm.io/gorm"
)

// Location 地点模型
type Location struct {
	ID          string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name        string         `gorm:"type:varchar(200)" json:"name"`
	Address     string         `gorm:"type:varchar(500)" json:"address"`
	Latitude    float64        `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude   float64        `gorm:"type:decimal(11,8)" json:"longitude"`
	PhotoCount  int32          `gorm:"default:0" json:"photo_count"`
	Description string         `gorm:"type:text" json:"description"`
	CoverImage  string         `gorm:"type:varchar(500)" json:"cover_image"`
	CreatedBy   string         `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// TableName 指定表名
func (Location) TableName() string {
	return "locations"
}