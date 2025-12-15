package model

import (
	"time"
	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID        string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string         `gorm:"type:varchar(36);index" json:"user_id"`
	MemoryID  string         `gorm:"type:varchar(36);index" json:"memory_id"`
	Content   string         `gorm:"type:text" json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	
	// 关联
	User   User   `gorm:"foreignKey:UserID" json:"user"`
	Memory Memory `gorm:"foreignKey:MemoryID" json:"memory"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}