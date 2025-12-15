package model

import (
	"time"
	"gorm.io/gorm"
)

// Memory 记忆模型
type Memory struct {
	ID              string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID          string         `gorm:"type:varchar(36);index" json:"user_id"`
	LocationID      string         `gorm:"type:varchar(36);index" json:"location_id"`
	ImageURL        string         `gorm:"type:varchar(500)" json:"image_url"`
	Thumbnail       string         `gorm:"type:varchar(500)" json:"thumbnail"`
	Description     string         `gorm:"type:text" json:"description"`
	Latitude        float64        `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude       float64        `gorm:"type:decimal(11,8)" json:"longitude"`
	LocationName    string         `gorm:"type:varchar(200)" json:"location_name"`
	LocationAddress string         `gorm:"type:varchar(500)" json:"location_address"`
	PrivacyLevel    string         `gorm:"type:varchar(20);default:'public'" json:"privacy_level"`
	LikeCount       int32          `gorm:"default:0" json:"like_count"`
	CommentCount    int32          `gorm:"default:0" json:"comment_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	
	// 关联
	User     User     `gorm:"foreignKey:UserID" json:"user"`
	Location Location `gorm:"foreignKey:LocationID" json:"location"`
}

// MemoryLike 记忆点赞模型
type MemoryLike struct {
	ID       string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID   string    `gorm:"type:varchar(36);index" json:"user_id"`
	MemoryID string    `gorm:"type:varchar(36);index" json:"memory_id"`
	CreatedAt time.Time `json:"created_at"`
	
	// 联合唯一索引
	User   User   `gorm:"foreignKey:UserID" json:"user"`
	Memory Memory `gorm:"foreignKey:MemoryID" json:"memory"`
}

// TableName 指定表名
func (Memory) TableName() string {
	return "memories"
}

func (MemoryLike) TableName() string {
	return "memory_likes"
}