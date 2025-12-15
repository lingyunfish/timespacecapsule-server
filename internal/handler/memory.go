package handler

import (
	"context"
	"fmt"
	"time"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// MemoryHandler 记忆处理器
type MemoryHandler struct {
	pb.UnimplementedMemoryServiceServer
	memorySvc *service.MemoryService
	authSvc   *service.AuthService
}

// NewMemoryHandler 创建记忆处理器
func NewMemoryHandler(memorySvc *service.MemoryService, authSvc *service.AuthService) *MemoryHandler {
	return &MemoryHandler{
		memorySvc: memorySvc,
		authSvc:   authSvc,
	}
}

// GetLocationMemories 获取地点的记忆列表
func (h *MemoryHandler) GetLocationMemories(ctx context.Context, req *pb.GetLocationMemoriesRequest) (*pb.GetLocationMemoriesResponse, error) {
	memories, hasMore, err := h.memorySvc.GetLocationMemories(req.LocationId, req.Filter, req.Page, req.PageSize)
	if err != nil {
		return &pb.GetLocationMemoriesResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("获取记忆列表失败: %v", err),
			},
		}, nil
	}

	var pbMemories []*pb.Memory
	for _, memory := range memories {
		pbMemory := &pb.Memory{
			Id:          memory.ID,
			Thumbnail:   memory.Thumbnail,
			OriginalUrl: memory.ImageURL,
			Description: memory.Description,
			Author: &pb.Author{
				Id:     memory.User.ID,
				Name:   memory.User.NickName,
				Avatar: memory.User.AvatarURL,
			},
			Likes:       memory.LikeCount,
			Comments:    memory.CommentCount,
			IsLiked:     false, // 需要根据当前用户判断
			TimeAgo:     formatTimeAgo(memory.CreatedAt),
			PublishTime: memory.CreatedAt.Format(time.RFC3339),
		}
		pbMemories = append(pbMemories, pbMemory)
	}

	return &pb.GetLocationMemoriesResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		MemoryList: &pb.MemoryList{
			Photos:  pbMemories,
			HasMore: hasMore,
		},
	}, nil
}

// PublishMemory 发布记忆
func (h *MemoryHandler) PublishMemory(ctx context.Context, req *pb.PublishMemoryRequest) (*pb.PublishMemoryResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.PublishMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	memoryID, err := h.memorySvc.PublishMemory(
		userID, req.ImageUrl, req.Thumbnail, req.Description,
		req.Latitude, req.Longitude, req.LocationName, req.LocationAddress, req.PrivacyLevel,
	)
	if err != nil {
		return &pb.PublishMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("发布记忆失败: %v", err),
			},
		}, nil
	}

	return &pb.PublishMemoryResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		MemoryId: memoryID,
	}, nil
}

// GetMemoryDetail 获取记忆详情
func (h *MemoryHandler) GetMemoryDetail(ctx context.Context, req *pb.GetMemoryDetailRequest) (*pb.GetMemoryDetailResponse, error) {
	var userID string
	if req.Token != "" {
		userID, _ = h.authSvc.ExtractUserID(req.Token)
	}

	memory, err := h.memorySvc.GetMemoryDetail(req.MemoryId, userID)
	if err != nil {
		return &pb.GetMemoryDetailResponse{
			Common: &pb.CommonResponse{
				Code:    1004,
				Message: "记忆不存在",
			},
		}, nil
	}

	return &pb.GetMemoryDetailResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Memory: &pb.Memory{
			Id:          memory.ID,
			Thumbnail:   memory.Thumbnail,
			OriginalUrl: memory.ImageURL,
			Description: memory.Description,
			Author: &pb.Author{
				Id:     memory.User.ID,
				Name:   memory.User.NickName,
				Avatar: memory.User.AvatarURL,
			},
			Likes:       memory.LikeCount,
			Comments:    memory.CommentCount,
			IsLiked:     false, // 需要根据当前用户判断
			TimeAgo:     formatTimeAgo(memory.CreatedAt),
			PublishTime: memory.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// LikeMemory 点赞记忆
func (h *MemoryHandler) LikeMemory(ctx context.Context, req *pb.LikeMemoryRequest) (*pb.LikeMemoryResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.LikeMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	err = h.memorySvc.LikeMemory(userID, req.MemoryId)
	if err != nil {
		return &pb.LikeMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("点赞失败: %v", err),
			},
		}, nil
	}

	return &pb.LikeMemoryResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
	}, nil
}

// UnlikeMemory 取消点赞
func (h *MemoryHandler) UnlikeMemory(ctx context.Context, req *pb.UnlikeMemoryRequest) (*pb.UnlikeMemoryResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.UnlikeMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	err = h.memorySvc.UnlikeMemory(userID, req.MemoryId)
	if err != nil {
		return &pb.UnlikeMemoryResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("取消点赞失败: %v", err),
			},
		}, nil
	}

	return &pb.UnlikeMemoryResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
	}, nil
}

// GetUserMemories 获取用户的记忆列表
func (h *MemoryHandler) GetUserMemories(ctx context.Context, req *pb.GetUserMemoriesRequest) (*pb.GetUserMemoriesResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.GetUserMemoriesResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	memories, hasMore, err := h.memorySvc.GetUserMemories(userID, req.Page, req.PageSize)
	if err != nil {
		return &pb.GetUserMemoriesResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("获取用户记忆失败: %v", err),
			},
		}, nil
	}

	var pbMemories []*pb.Memory
	for _, memory := range memories {
		pbMemory := &pb.Memory{
			Id:          memory.ID,
			Thumbnail:   memory.Thumbnail,
			OriginalUrl: memory.ImageURL,
			Description: memory.Description,
			Author: &pb.Author{
				Id:     memory.User.ID,
				Name:   memory.User.NickName,
				Avatar: memory.User.AvatarURL,
			},
			Likes:       memory.LikeCount,
			Comments:    memory.CommentCount,
			IsLiked:     false,
			TimeAgo:     formatTimeAgo(memory.CreatedAt),
			PublishTime: memory.CreatedAt.Format(time.RFC3339),
		}
		pbMemories = append(pbMemories, pbMemory)
	}

	return &pb.GetUserMemoriesResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		MemoryList: &pb.MemoryList{
			Photos:  pbMemories,
			HasMore: hasMore,
		},
	}, nil
}

// formatTimeAgo 格式化时间为"多久前"
func formatTimeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		return fmt.Sprintf("%d分钟前", int(diff.Minutes()))
	} else if diff < 24*time.Hour {
		return fmt.Sprintf("%d小时前", int(diff.Hours()))
	} else if diff < 30*24*time.Hour {
		return fmt.Sprintf("%d天前", int(diff.Hours()/24))
	} else {
		return t.Format("2006-01-02")
	}
}