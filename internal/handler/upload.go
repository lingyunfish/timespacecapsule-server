package handler

import (
	"io"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
)

// UploadHandler 上传处理器
type UploadHandler struct {
	pb.UnimplementedUploadServiceServer
	uploadSvc *service.UploadService
	authSvc   *service.AuthService
}

// NewUploadHandler 创建上传处理器
func NewUploadHandler(uploadSvc *service.UploadService, authSvc *service.AuthService) *UploadHandler {
	return &UploadHandler{
		uploadSvc: uploadSvc,
		authSvc:   authSvc,
	}
}

// UploadImage 上传图片
func (h *UploadHandler) UploadImage(stream pb.UploadService_UploadImageServer) error {
	var info *pb.UploadImageInfo
	var imageData []byte

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		switch data := req.Data.(type) {
		case *pb.UploadImageRequest_Info:
			info = data.Info
			// 验证用户身份
			_, err := h.authSvc.ExtractUserID(info.Token)
			if err != nil {
				return stream.SendAndClose(&pb.UploadImageResponse{
					Common: &pb.CommonResponse{
						Code:    1002,
						Message: "用户未登录",
					},
				})
			}
		case *pb.UploadImageRequest_Chunk:
			imageData = append(imageData, data.Chunk...)
		}
	}

	if info == nil {
		return stream.SendAndClose(&pb.UploadImageResponse{
			Common: &pb.CommonResponse{
				Code:    1001,
				Message: "缺少文件信息",
			},
		})
	}

	// 创建字节读取器
	reader := &bytesReader{data: imageData}

	// 上传文件
	result, err := h.uploadSvc.UploadImage(info.FileName, info.FileType, info.FileSize, reader)
	if err != nil {
		return stream.SendAndClose(&pb.UploadImageResponse{
			Common: &pb.CommonResponse{
				Code:    2001,
				Message: err.Error(),
			},
		})
	}

	return stream.SendAndClose(&pb.UploadImageResponse{
		Common: &pb.CommonResponse{
			Code:    0,
			Message: "success",
		},
		Url:       result.URL,
		Thumbnail: result.Thumbnail,
		Size:      result.Size,
		Width:     result.Width,
		Height:    result.Height,
	})
}

// bytesReader 字节读取器
type bytesReader struct {
	data []byte
	pos  int
}

func (r *bytesReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}