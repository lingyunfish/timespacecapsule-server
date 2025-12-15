package config

import (
	"fmt"
	"timespacecapsule/internal/model"
	
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDatabase 初始化数据库连接
func InitDatabase(cfg *Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}

	// 自动迁移数据库表
	err = db.AutoMigrate(
		&model.User{},
		&model.UserStats{},
		&model.Location{},
		&model.Memory{},
		&model.MemoryLike{},
		&model.Comment{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %v", err)
	}

	// 创建索引
	if err := createIndexes(db); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %v", err)
	}

	return db, nil
}

// createIndexes 创建数据库索引
func createIndexes(db *gorm.DB) error {
	// 用户表索引
	db.Exec("CREATE INDEX IF NOT EXISTS idx_users_open_id ON users(open_id)")
	
	// 地点表索引
	db.Exec("CREATE INDEX IF NOT EXISTS idx_locations_lat_lng ON locations(latitude, longitude)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_locations_name ON locations(name)")
	
	// 记忆表索引
	db.Exec("CREATE INDEX IF NOT EXISTS idx_memories_user_id ON memories(user_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_memories_location_id ON memories(location_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_memories_created_at ON memories(created_at)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_memories_lat_lng ON memories(latitude, longitude)")
	
	// 点赞表索引
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_memory_likes_user_memory ON memory_likes(user_id, memory_id)")
	
	// 评论表索引
	db.Exec("CREATE INDEX IF NOT EXISTS idx_comments_memory_id ON comments(memory_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_comments_user_id ON comments(user_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_comments_created_at ON comments(created_at)")
	
	return nil
}