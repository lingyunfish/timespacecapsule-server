package service

import (
	"timespacecapsule/internal/model"
	
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommentService 评论服务
type CommentService struct {
	db *gorm.DB
}

// NewCommentService 创建评论服务
func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{
		db: db,
	}
}

// GetComments 获取评论列表
func (s *CommentService) GetComments(memoryID string, page, pageSize int32) ([]*model.Comment, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	
	var comments []*model.Comment
	err := s.db.Where("memory_id = ?", memoryID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nick_name, avatar_url")
		}).
		Order("created_at DESC").
		Offset(int(offset)).Limit(int(pageSize)).Find(&comments).Error

	return comments, err
}

// CreateComment 发表评论
func (s *CommentService) CreateComment(userID, memoryID, content string) (string, error) {
	comment := model.Comment{
		ID:       uuid.New().String(),
		UserID:   userID,
		MemoryID: memoryID,
		Content:  content,
	}

	tx := s.db.Begin()

	// 创建评论
	if err := tx.Create(&comment).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	// 更新记忆评论数
	if err := tx.Model(&model.Memory{}).Where("id = ?", memoryID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	return comment.ID, nil
}

// DeleteComment 删除评论
func (s *CommentService) DeleteComment(userID, commentID string) error {
	// 查找评论
	var comment model.Comment
	err := s.db.Where("id = ? AND user_id = ?", commentID, userID).First(&comment).Error
	if err != nil {
		return err
	}

	tx := s.db.Begin()

	// 删除评论
	if err := tx.Delete(&comment).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 更新记忆评论数
	if err := tx.Model(&model.Memory{}).Where("id = ?", comment.MemoryID).
		UpdateColumn("comment_count", gorm.Expr("comment_count - 1")).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}