 package service
 
import (
	"errors"
	"time"
	"database/sql"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 	"github.com/energy-monitor/backend/pkg/config"
 	"github.com/energy-monitor/backend/pkg/logger"
 )
 
 type AuthService struct {
 	userRepo  *postgres.UserRepo
 	jwtConfig *config.JWTConfig
 }
 
 func NewAuthService(userRepo *postgres.UserRepo, jwtCfg *config.JWTConfig) *AuthService {
 	return &AuthService{userRepo: userRepo, jwtConfig: jwtCfg}
 }
 
 func (s *AuthService) Login(username, password string) (*model.LoginResponse, error) {
 	user, err := s.userRepo.FindByUsername(username)
 	if err != nil {
 		return nil, errors.New("invalid username or password")
 	}
 	if user.Status == 0 {
 		return nil, errors.New("account disabled")
 	}
 	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
 		return nil, errors.New("invalid username or password")
 	}
 	accessToken, err := s.generateToken(user, 2*time.Hour)
 	if err != nil {
 		return nil, err
 	}
 	refreshToken, err := s.generateToken(user, 7*24*time.Hour)
 	if err != nil {
 		return nil, err
 	}
 	return &model.LoginResponse{
 		AccessToken:  accessToken,
 		RefreshToken: refreshToken,
 		User:         *user,
 	}, nil
 }
 
 func (s *AuthService) generateToken(user *model.User, duration time.Duration) (string, error) {
 	claims := jwt.MapClaims{
 		"user_id":  user.ID,
 		"username": user.Username,
 		"role_id":  user.RoleID,
 		"exp":      time.Now().Add(duration).Unix(),
 	}
 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
 	tokenStr, err := token.SignedString([]byte(s.jwtConfig.Secret))
 	if err != nil {
 		logger.Error.Printf("failed to sign token: %v", err)
 		return "", err
 	}
 	return tokenStr, nil
 }
 
 func (s *AuthService) ValidateToken(tokenStr string) (int64, string, int64, error) {
 	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
 		return []byte(s.jwtConfig.Secret), nil
 	})
 	if err != nil || !token.Valid {
 		return 0, "", 0, errors.New("invalid token")
 	}
 	claims, ok := token.Claims.(jwt.MapClaims)
 	if !ok {
 		return 0, "", 0, errors.New("invalid claims")
 	}
 	userID := int64(claims["user_id"].(float64))
 	username := claims["username"].(string)
 	roleID := int64(claims["role_id"].(float64))
 	return userID, username, roleID, nil
 }
 
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (s *AuthService) ChangePassword(userID int64, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("用户不存在")
		}
		return errors.New("系统错误")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("旧密码错误")
	}
	hash, err := s.HashPassword(newPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}
	return s.userRepo.UpdatePassword(userID, hash)
}

func (s *AuthService) RefreshToken(tokenStr string) (*model.LoginResponse, error) {
	userID, username, roleID, err := s.ValidateToken(tokenStr)
	if err != nil {
		return nil, errors.New("无效或过期的 refresh token")
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	if user == nil || user.Status == 0 {
		return nil, errors.New("账号已被禁用")
	}

	// Re-issue with current username and roleID from DB
	user.Username = username
	user.RoleID = roleID

	accessToken, err := s.generateToken(user, 2*time.Hour)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.generateToken(user, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         *user,
	}, nil
}
