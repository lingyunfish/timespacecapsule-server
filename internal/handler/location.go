package handler

import (
	"context"
	"fmt"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// LocationHandler 地点处理器
type LocationHandler struct {
	pb.UnimplementedLocationServiceServer
	locationSvc *service.LocationService
	authSvc     *service.AuthService
}

// NewLocationHandler 创建地点处理器
func NewLocationHandler(locationSvc *service.LocationService, authSvc *service.AuthService) *LocationHandler {
	return &LocationHandler{
		locationSvc: locationSvc,
		authSvc:     authSvc,
	}
}

// GetNearbyLocations 获取附近记忆点
func (h *LocationHandler) GetNearbyLocations(ctx context.Context, req *pb.GetNearbyLocationsRequest) (*pb.GetNearbyLocationsResponse, error) {
	locations, err := h.locationSvc.GetNearbyLocations(req.Latitude, req.Longitude, req.Radius)
	if err != nil {
		return &pb.GetNearbyLocationsResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("获取附近地点失败: %v", err),
			},
		}, nil
	}

	var pbLocations []*pb.Location
	for _, loc := range locations {
		pbLocation := &pb.Location{
			Id:         loc.ID,
			Name:       loc.Name,
			Address:    loc.Address,
			Latitude:   loc.Latitude,
			Longitude:  loc.Longitude,
			PhotoCount: loc.PhotoCount,
			Description: loc.Description,
			CoverImage: loc.CoverImage,
		}

		// 添加照片信息（这里需要从关联的记忆中获取）
		// 简化处理，实际应该从数据库查询
		pbLocation.Photos = []*pb.Photo{}

		pbLocations = append(pbLocations, pbLocation)
	}

	return &pb.GetNearbyLocationsResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Locations: pbLocations,
	}, nil
}

// GetLocationDetail 获取地点详情
func (h *LocationHandler) GetLocationDetail(ctx context.Context, req *pb.GetLocationDetailRequest) (*pb.GetLocationDetailResponse, error) {
	location, err := h.locationSvc.GetLocationDetail(req.LocationId)
	if err != nil {
		return &pb.GetLocationDetailResponse{
			Common: &pb.CommonResponse{
				Code:    1004,
				Message: "地点不存在",
			},
		}, nil
	}

	return &pb.GetLocationDetailResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Location: &pb.Location{
			Id:          location.ID,
			Name:        location.Name,
			Address:     location.Address,
			Latitude:    location.Latitude,
			Longitude:   location.Longitude,
			PhotoCount:  location.PhotoCount,
			Description: location.Description,
			CoverImage:  location.CoverImage,
		},
	}, nil
}

// SearchLocations 搜索地点
func (h *LocationHandler) SearchLocations(ctx context.Context, req *pb.SearchLocationsRequest) (*pb.SearchLocationsResponse, error) {
	locations, err := h.locationSvc.SearchLocations(req.Keyword)
	if err != nil {
		return &pb.SearchLocationsResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("搜索失败: %v", err),
			},
		}, nil
	}

	var pbLocations []*pb.Location
	for _, loc := range locations {
		pbLocations = append(pbLocations, &pb.Location{
			Id:        loc.ID,
			Name:      loc.Name,
			Address:   loc.Address,
			Latitude:  loc.Latitude,
			Longitude: loc.Longitude,
		})
	}

	return &pb.SearchLocationsResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Locations: pbLocations,
	}, nil
}

// CreateLocation 创建新地点
func (h *LocationHandler) CreateLocation(ctx context.Context, req *pb.CreateLocationRequest) (*pb.CreateLocationResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.CreateLocationResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	locationID, err := h.locationSvc.CreateLocation(userID, req.Name, req.Address, req.Latitude, req.Longitude, req.Description)
	if err != nil {
		return &pb.CreateLocationResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("创建地点失败: %v", err),
			},
		}, nil
	}

	return &pb.CreateLocationResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		LocationId: locationID,
	}, nil
}