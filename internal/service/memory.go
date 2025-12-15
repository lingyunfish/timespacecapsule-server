package service

import (
	"fmt"
	"timespacecapsule/internal/model"
	
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MemoryService 记忆服务
type MemoryService struct {
	db          *gorm.DB
	locationSvc *LocationService
}

// NewMemoryService 创建记忆服务
func NewMemoryService(db *gorm.DB, locationSvc *LocationService) *MemoryService {
	return &MemoryService{
		db:          db,
		locationSvc: locationSvc,
	}
}

// GetLocationMemories 获取地点的记忆列表
func (s *MemoryService) GetLocationMemories(locationID, filter string, page, pageSize int32) ([]*model.Memory, bool, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	query := s.db.Where("location_id = ? AND privacy_level = 'public'", locationID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nick_name, avatar_url")
		})

	// 根据筛选条件排序
	switch filter {
	case "popular":
		query = query.Order("like_count DESC, created_at DESC")
	case "timeline":
		query = query.Order("created_at ASC")
	case "nearby":
		// 这里可以根据用户当前位置排序，暂时按创建时间
		query = query.Order("created_at DESC")
	default: // latest
		query = query.Order("created_at DESC")
	}

	var memories []*model.Memory
	err := query.Offset(int(offset)).Limit(int(pageSize + 1)).Find(&memories).Error
	if err != nil {
		return nil, false, err
	}

	hasMore := len(memories) > int(pageSize)
	if hasMore {
		memories = memories[:pageSize]
	}

	return memories, hasMore, nil
}

// PublishMemory 发布记忆
func (s *MemoryService) PublishMemory(userID, imageURL, thumbnail, description string, 
	lat, lng float64, locationName, locationAddress, privacyLevel string) (string, error) {
	
	// 查找或创建地点
	var location model.Location
	err := s.db.Where("latitude = ? AND longitude = ? AND name = ?", lat, lng, locationName).
		First(&location).Error
	
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新地点
			locationID, err := s.locationSvc.CreateLocation(userID, locationName, locationAddress, lat, lng, "")
			if err != nil {
				return "", err
			}
			location.ID = locationID
		} else {
			return "", err
		}
	}

	// 创建记忆
	memory := model.Memory{
		ID:              uuid.New().String(),
		UserID:          userID,
		LocationID:      location.ID,
		ImageURL:        imageURL,
		Thumbnail:       thumbnail,
		Description:     description,
		Latitude:        lat,
		Longitude:       lng,
		LocationName:    locationName,
		LocationAddress: locationAddress,
		PrivacyLevel:    privacyLevel,
	}

	err = s.db.Create(&memory).Error
	if err != nil {
		return "", err
	}

	// 更新地点照片数量
	go s.locationSvc.UpdateLocationPhotoCount(location.ID)

	return memory.ID, nil
}

// GetMemoryDetail 获取记忆详情
func (s *MemoryService) GetMemoryDetail(memoryID, userID string) (*model.Memory, error) {
	var memory model.Memory
	err := s.db.Where("id = ?", memoryID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nick_name, avatar_url")
		}).
		First(&memory).Error
	
	if err != nil {
		return nil, err
	}

	// 检查是否已点赞
	if userID != "" {
		var like model.MemoryLike
		s.db.Where("user_id = ? AND memory_id = ?", userID, memoryID).First(&like)
		// 这里需要在Memory模型中添加IsLiked字段或者通过其他方式处理
	}

	return &memory, nil
}

// LikeMemory 点赞记忆
func (s *MemoryService) LikeMemory(userID, memoryID string) error {
	// 检查是否已经点赞
	var existingLike model.MemoryLike
	err := s.db.Where("user_id = ? AND memory_id = ?", userID, memoryID).First(&existingLike).Error
	if err == nil {
		return fmt.Errorf("already liked")
	}

	// 创建点赞记录
	like := model.MemoryLike{
		ID:       uuid.New().String(),
		UserID:   userID,
		MemoryID: memoryID,
	}

	tx := s.db.Begin()
	
	// 创建点赞记录
	if err := tx.Create(&like).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 更新记忆点赞数
	if err := tx.Model(&model.Memory{}).Where("id = ?", memoryID).
		UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// UnlikeMemory 取消点赞
func (s *MemoryService) UnlikeMemory(userID, memoryID string) error {
	tx := s.db.Begin()

	// 删除点赞记录
	result := tx.Where("user_id = ? AND memory_id = ?", userID, memoryID).Delete(&model.MemoryLike{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return fmt.Errorf("like not found")
	}

	// 更新记忆点赞数
	if err := tx.Model(&model.Memory{}).Where("id = ?", memoryID).
		UpdateColumn("like_count", gorm.Expr("like_count - 1")).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// GetUserMemories 获取用户的记忆列表
func (s *MemoryService) GetUserMemories(userID string, page, pageSize int32) ([]*model.Memory, bool, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	
	var memories []*model.Memory
	err := s.db.Where("user_id = ?", userID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nick_name, avatar_url")
		}).
		Order("created_at DESC").
		Offset(int(offset)).Limit(int(pageSize + 1)).Find(&memories).Error
	
	if err != nil {
		return nil, false, err
	}

	hasMore := len(memories) > int(pageSize)
	if hasMore {
		memories = memories[:pageSize]
	}

	return memories, hasMore, nil
}