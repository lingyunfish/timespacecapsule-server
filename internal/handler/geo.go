package handler

import (
	"context"
	"fmt"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// GeoHandler 地理服务处理器
type GeoHandler struct {
	pb.UnimplementedGeoServiceServer
	geoSvc *service.GeoService
}

// NewGeoHandler 创建地理服务处理器
func NewGeoHandler(geoSvc *service.GeoService) *GeoHandler {
	return &GeoHandler{
		geoSvc: geoSvc,
	}
}

// ReverseGeocode 逆地理编码
func (h *GeoHandler) ReverseGeocode(ctx context.Context, req *pb.ReverseGeocodeRequest) (*pb.ReverseGeocodeResponse, error) {
	location, err := h.geoSvc.ReverseGeocode(req.Latitude, req.Longitude)
	if err != nil {
		return &pb.ReverseGeocodeResponse{
			Common: &pb.CommonResponse{
				Code:    2003,
				Message: fmt.Sprintf("地理编码失败: %v", err),
			},
		}, nil
	}

	return &pb.ReverseGeocodeResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Location: &pb.GeoLocation{
			Name:     location.Name,
			Address:  location.Address,
			City:     location.City,
			District: location.District,
		},
	}, nil
}

// VerifyLocation 验证用户位置
func (h *GeoHandler) VerifyLocation(ctx context.Context, req *pb.VerifyLocationRequest) (*pb.VerifyLocationResponse, error) {
	verification := h.geoSvc.VerifyLocation(req.Latitude, req.Longitude, req.TargetLat, req.TargetLng)

	return &pb.VerifyLocationResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Verification: &pb.LocationVerification{
			IsValid:     verification.IsValid,
			Distance:    verification.Distance,
			MaxDistance: verification.MaxDistance,
		},
	}, nil
}