package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"timespacecapsule/internal/config"
	"timespacecapsule/internal/model"
	
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db      *gorm.DB
	config  *config.Config
	authSvc *AuthService
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, cfg *config.Config, authSvc *AuthService) *UserService {
	return &UserService{
		db:      db,
		config:  cfg,
		authSvc: authSvc,
	}
}

// WeChatLoginResponse 微信登录响应
type WeChatLoginResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// Login 微信登录
func (s *UserService) Login(code string) (*model.User, string, error) {
	// 调用微信API获取openid
	openID, err := s.getWeChatOpenID(code)
	if err != nil {
		return nil, "", err
	}

	// 查找或创建用户
	var user model.User
	err = s.db.Where("open_id = ?", openID).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新用户
			user = model.User{
				ID:     uuid.New().String(),
				OpenID: openID,
				NickName: "用户" + uuid.New().String()[:8],
			}
			if err := s.db.Create(&user).Error; err != nil {
				return nil, "", err
			}
			
			// 创建用户统计
			stats := model.UserStats{
				UserID: user.ID,
			}
			s.db.Create(&stats)
		} else {
			return nil, "", err
		}
	}

	// 生成token
	token, err := s.authSvc.GenerateToken(user.ID)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(userID string) (*model.User, error) {
	var user model.User
	err := s.db.Where("id = ?", userID).First(&user).Error
	return &user, err
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(userID, nickName, avatarURL string) error {
	updates := make(map[string]interface{})
	if nickName != "" {
		updates["nick_name"] = nickName
	}
	if avatarURL != "" {
		updates["avatar_url"] = avatarURL
	}
	updates["updated_at"] = time.Now()

	return s.db.Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error
}

// GetUserStats 获取用户统计
func (s *UserService) GetUserStats(userID string) (*model.UserStats, error) {
	var stats model.UserStats
	err := s.db.Where("user_id = ?", userID).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建默认统计
			stats = model.UserStats{
				UserID: userID,
			}
			s.db.Create(&stats)
			return &stats, nil
		}
		return nil, err
	}
	return &stats, nil
}

// getWeChatOpenID 获取微信OpenID
func (s *UserService) getWeChatOpenID(code string) (string, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		s.config.WeChat.AppID, s.config.WeChat.AppSecret, code)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result WeChatLoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("wechat api error: %s", result.ErrMsg)
	}

	return result.OpenID, nil
}