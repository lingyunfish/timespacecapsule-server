package service

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
)

// GeoService 地理服务
type GeoService struct {
	// 这里可以配置第三方地图服务的API Key
	apiKey string
}

// NewGeoService 创建地理服务
func NewGeoService(apiKey string) *GeoService {
	return &GeoService{
		apiKey: apiKey,
	}
}

// GeoLocation 地理位置信息
type GeoLocation struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	City     string `json:"city"`
	District string `json:"district"`
}

// LocationVerification 位置验证结果
type LocationVerification struct {
	IsValid     bool    `json:"is_valid"`
	Distance    float64 `json:"distance"`
	MaxDistance float64 `json:"max_distance"`
}

// ReverseGeocode 逆地理编码
func (s *GeoService) ReverseGeocode(lat, lng float64) (*GeoLocation, error) {
	// 这里使用高德地图API作为示例，实际使用时需要替换为真实的API Key
	baseURL := "https://restapi.amap.com/v3/geocode/regeo"
	params := url.Values{}
	params.Set("key", s.apiKey)
	params.Set("location", fmt.Sprintf("%.6f,%.6f", lng, lat))
	params.Set("output", "json")

	resp, err := http.Get(baseURL + "?" + params.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		Regeocode struct {
			FormattedAddress string `json:"formatted_address"`
			AddressComponent struct {
				Province string `json:"province"`
				City     string `json:"city"`
				District string `json:"district"`
			} `json:"addressComponent"`
		} `json:"regeocode"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Status != "1" {
		return nil, fmt.Errorf("geocode api error: %s", result.Info)
	}

	return &GeoLocation{
		Name:     result.Regeocode.FormattedAddress,
		Address:  result.Regeocode.FormattedAddress,
		City:     result.Regeocode.AddressComponent.City,
		District: result.Regeocode.AddressComponent.District,
	}, nil
}

// VerifyLocation 验证用户位置
func (s *GeoService) VerifyLocation(userLat, userLng, targetLat, targetLng float64) *LocationVerification {
	distance := s.calculateDistance(userLat, userLng, targetLat, targetLng)
	maxDistance := 50.0 // 最大允许距离50米

	return &LocationVerification{
		IsValid:     distance <= maxDistance,
		Distance:    distance,
		MaxDistance: maxDistance,
	}
}

// calculateDistance 计算两点间距离（米）
func (s *GeoService) calculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000 // 地球半径（米）

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}