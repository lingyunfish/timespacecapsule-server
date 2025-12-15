package model

import (
	"time"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID         string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	OpenID     string         `gorm:"uniqueIndex;type:varchar(100)" json:"open_id"`
	NickName   string         `gorm:"type:varchar(100)" json:"nick_name"`
	AvatarURL  string         `gorm:"type:varchar(500)" json:"avatar_url"`
	Gender     int32          `gorm:"type:tinyint" json:"gender"`
	City       string         `gorm:"type:varchar(50)" json:"city"`
	Province   string         `gorm:"type:varchar(50)" json:"province"`
	Country    string         `gorm:"type:varchar(50)" json:"country"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// UserStats 用户统计
type UserStats struct {
	UserID       string `gorm:"primaryKey;type:varchar(36)" json:"user_id"`
	PublishCount int32  `gorm:"default:0" json:"publish_count"`
	LikeCount    int32  `gorm:"default:0" json:"like_count"`
	VisitCount   int32  `gorm:"default:0" json:"visit_count"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

func (UserStats) TableName() string {
	return "user_stats"
}