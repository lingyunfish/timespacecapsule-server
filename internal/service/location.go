package service

import (
	"math"
	"timespacecapsule/internal/model"
	
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LocationService 地点服务
type LocationService struct {
	db *gorm.DB
}

// NewLocationService 创建地点服务
func NewLocationService(db *gorm.DB) *LocationService {
	return &LocationService{
		db: db,
	}
}

// GetNearbyLocations 获取附近记忆点
func (s *LocationService) GetNearbyLocations(lat, lng float64, radius int32) ([]*model.Location, error) {
	if radius <= 0 {
		radius = 5000 // 默认5000米
	}

	// 计算经纬度范围
	latRange := float64(radius) / 111000.0 // 1度纬度约111km
	lngRange := latRange / math.Cos(lat*math.Pi/180.0)

	var locations []*model.Location
	err := s.db.Where("latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?",
		lat-latRange, lat+latRange, lng-lngRange, lng+lngRange).
		Preload("Photos", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, thumbnail").Limit(3)
		}).
		Find(&locations).Error

	return locations, err
}

// GetLocationDetail 获取地点详情
func (s *LocationService) GetLocationDetail(locationID string) (*model.Location, error) {
	var location model.Location
	err := s.db.Where("id = ?", locationID).First(&location).Error
	return &location, err
}

// SearchLocations 搜索地点
func (s *LocationService) SearchLocations(keyword string) ([]*model.Location, error) {
	var locations []*model.Location
	err := s.db.Where("name LIKE ? OR address LIKE ?", 
		"%"+keyword+"%", "%"+keyword+"%").
		Limit(20).Find(&locations).Error
	return locations, err
}

// CreateLocation 创建新地点
func (s *LocationService) CreateLocation(userID, name, address string, lat, lng float64, description string) (string, error) {
	location := model.Location{
		ID:          uuid.New().String(),
		Name:        name,
		Address:     address,
		Latitude:    lat,
		Longitude:   lng,
		Description: description,
		CreatedBy:   userID,
	}

	err := s.db.Create(&location).Error
	if err != nil {
		return "", err
	}

	return location.ID, nil
}

// UpdateLocationPhotoCount 更新地点照片数量
func (s *LocationService) UpdateLocationPhotoCount(locationID string) error {
	var count int64
	s.db.Model(&model.Memory{}).Where("location_id = ?", locationID).Count(&count)
	
	return s.db.Model(&model.Location{}).Where("id = ?", locationID).
		Update("photo_count", count).Error
}