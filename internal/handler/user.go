package handler

import (
	"context"
	"fmt"
	"time"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// UserHandler 用户处理器
type UserHandler struct {
	pb.UnimplementedUserServiceServer
	userSvc *service.UserService
	authSvc *service.AuthService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userSvc *service.UserService, authSvc *service.AuthService) *UserHandler {
	return &UserHandler{
		userSvc: userSvc,
		authSvc: authSvc,
	}
}

// Login 微信登录
func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	user, token, err := h.userSvc.Login(req.Code)
	if err != nil {
		return &pb.LoginResponse{
			Common: &pb.CommonResponse{
				Code:    1001,
				Message: err.Error(),
			},
		}, nil
	}

	return &pb.LoginResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Token: token,
		UserInfo: &pb.UserInfo{
			Id:         user.ID,
			OpenId:     user.OpenID,
			NickName:   user.NickName,
			AvatarUrl:  user.AvatarURL,
			Gender:     user.Gender,
			City:       user.City,
			Province:   user.Province,
			Country:    user.Country,
			CreateTime: user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// GetUserInfo 获取用户信息
func (h *UserHandler) GetUserInfo(ctx context.Context, req *pb.GetUserInfoRequest) (*pb.GetUserInfoResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.GetUserInfoResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	user, err := h.userSvc.GetUserInfo(userID)
	if err != nil {
		return &pb.GetUserInfoResponse{
			Common: &pb.CommonResponse{
				Code:    1004,
				Message: "用户不存在",
			},
		}, nil
	}

	return &pb.GetUserInfoResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		UserInfo: &pb.UserInfo{
			Id:         user.ID,
			OpenId:     user.OpenID,
			NickName:   user.NickName,
			AvatarUrl:  user.AvatarURL,
			Gender:     user.Gender,
			City:       user.City,
			Province:   user.Province,
			Country:    user.Country,
			CreateTime: user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// UpdateUser 更新用户信息
func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.UpdateUserResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	err = h.userSvc.UpdateUser(userID, req.NickName, req.AvatarUrl)
	if err != nil {
		return &pb.UpdateUserResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("更新失败: %v", err),
			},
		}, nil
	}

	return &pb.UpdateUserResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
	}, nil
}

// GetUserStats 获取用户统计
func (h *UserHandler) GetUserStats(ctx context.Context, req *pb.GetUserStatsRequest) (*pb.GetUserStatsResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.GetUserStatsResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	stats, err := h.userSvc.GetUserStats(userID)
	if err != nil {
		return &pb.GetUserStatsResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("获取统计失败: %v", err),
			},
		}, nil
	}

	return &pb.GetUserStatsResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Stats: &pb.UserStats{
			PublishCount: stats.PublishCount,
			LikeCount:    stats.LikeCount,
			VisitCount:   stats.VisitCount,
		},
	}, nil
}