package handler

import (
	"context"
	"fmt"
	"time"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// CommentHandler 评论处理器
type CommentHandler struct {
	pb.UnimplementedCommentServiceServer
	commentSvc *service.CommentService
	authSvc    *service.AuthService
}

// NewCommentHandler 创建评论处理器
func NewCommentHandler(commentSvc *service.CommentService, authSvc *service.AuthService) *CommentHandler {
	return &CommentHandler{
		commentSvc: commentSvc,
		authSvc:    authSvc,
	}
}

// GetComments 获取评论列表
func (h *CommentHandler) GetComments(ctx context.Context, req *pb.GetCommentsRequest) (*pb.GetCommentsResponse, error) {
	comments, err := h.commentSvc.GetComments(req.MemoryId, req.Page, req.PageSize)
	if err != nil {
		return &pb.GetCommentsResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("获取评论失败: %v", err),
			},
		}, nil
	}

	var pbComments []*pb.Comment
	for _, comment := range comments {
		pbComment := &pb.Comment{
			Id: comment.ID,
			Author: &pb.Author{
				Id:     comment.User.ID,
				Name:   comment.User.NickName,
				Avatar: comment.User.AvatarURL,
			},
			Content:    comment.Content,
			TimeAgo:    formatTimeAgo(comment.CreatedAt),
			CreateTime: comment.CreatedAt.Format(time.RFC3339),
		}
		pbComments = append(pbComments, pbComment)
	}

	return &pb.GetCommentsResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Comments: pbComments,
	}, nil
}

// CreateComment 发表评论
func (h *CommentHandler) CreateComment(ctx context.Context, req *pb.CreateCommentRequest) (*pb.CreateCommentResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.CreateCommentResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	commentID, err := h.commentSvc.CreateComment(userID, req.MemoryId, req.Content)
	if err != nil {
		return &pb.CreateCommentResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("发表评论失败: %v", err),
			},
		}, nil
	}

	return &pb.CreateCommentResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		CommentId: commentID,
	}, nil
}

// DeleteComment 删除评论
func (h *CommentHandler) DeleteComment(ctx context.Context, req *pb.DeleteCommentRequest) (*pb.DeleteCommentResponse, error) {
	userID, err := h.authSvc.ExtractUserID(req.Token)
	if err != nil {
		return &pb.DeleteCommentResponse{
			Common: &pb.CommonResponse{
				Code:    1002,
				Message: "用户未登录",
			},
		}, nil
	}

	err = h.commentSvc.DeleteComment(userID, req.CommentId)
	if err != nil {
		return &pb.DeleteCommentResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: fmt.Sprintf("删除评论失败: %v", err),
			},
		}, nil
	}

	return &pb.DeleteCommentResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
	}, nil
}

