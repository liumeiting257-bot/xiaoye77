package services

import (
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"saas-backend-gin/database"
	"saas-backend-gin/models"
)

type UserService struct{}

var userServiceInstance *UserService

func NewUserService() *UserService {
	return &UserService{}
}

// GetUserService returns singleton UserService instance
func GetUserService() *UserService {
	if userServiceInstance == nil {
		userServiceInstance = &UserService{}
	}
	return userServiceInstance
}

// RegisterRequest for user registration
type RegisterRequest struct {
	Username string
	Email    string
	Password string
}

// LoginRequest for user login
type LoginRequest struct {
	Username string
	Password string
}

// UpdateProfileRequest for profile updates
type UpdateProfileRequest struct {
	Username        *string
	Email           *string
	Password        *string
	CurrentPassword string
}

// RegisterUser creates a new user account
func (s *UserService) RegisterUser(req RegisterRequest) (*models.User, error) {
	// Check if email already exists
	var existing models.User
	if err := database.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		return nil, errors.New("email_already_exists")
	}

	// Check if username already exists
	if err := database.DB.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		return nil, errors.New("username_already_exists")
	}

	u := models.User{
		ID:       uuid.New().String(),
		Username: req.Username,
		Email:    req.Email,
	}

	if err := u.SetPassword(req.Password); err != nil {
		return nil, err
	}

	if err := database.DB.Create(&u).Error; err != nil {
		return nil, err
	}

	return &u, nil
}

// LoginUser authenticates user credentials
func (s *UserService) LoginUser(req LoginRequest) (*models.User, error) {
	var u models.User
	if err := database.DB.Where("username = ? OR email = ?", req.Username, req.Username).First(&u).Error; err != nil {
		log.Printf("Login failed: User not found for username: %s", req.Username)
		return nil, errors.New("user_not_found")
	}

	if !u.CheckPassword(req.Password) {
		log.Printf("Login failed: Password mismatch for user: %s", u.Username)
		return nil, errors.New("incorrect_password")
	}

	return &u, nil
}

// GetUserProfile retrieves user profile by ID
func (s *UserService) GetUserProfile(userID string) (*models.User, error) {
	log.Printf("GetProfile userID: %s", userID)
	var u models.User
	if err := database.DB.Where("id = ?", userID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user_not_found")
		}
		return nil, err
	}
	return &u, nil
}

// UpdateUserProfile updates user profile information
func (s *UserService) UpdateUserProfile(userID string, req UpdateProfileRequest) (*models.User, error) {
	var u models.User
	if err := database.DB.Where("id = ?", userID).First(&u).Error; err != nil {
		return nil, errors.New("user_not_found")
	}

	// Verify current password
	if !u.CheckPassword(req.CurrentPassword) {
		return nil, errors.New("incorrect_password")
	}

	// Check if email is already used by another user
	if req.Email != nil && *req.Email != u.Email {
		var existing models.User
		if err := database.DB.Where("email = ? AND id != ?", *req.Email, userID).First(&existing).Error; err == nil {
			return nil, errors.New("email_already_exists")
		}
		u.Email = *req.Email
	}

	// Check if username is already used by another user
	if req.Username != nil && *req.Username != u.Username {
		var existing models.User
		if err := database.DB.Where("username = ? AND id != ?", *req.Username, userID).First(&existing).Error; err == nil {
			return nil, errors.New("username_already_exists")
		}
		u.Username = *req.Username
	}

	// Update password if provided
	if req.Password != nil {
		if err := u.SetPassword(*req.Password); err != nil {
			return nil, err
		}
	}

	if err := database.DB.Save(&u).Error; err != nil {
		return nil, err
	}

	return &u, nil
}

// UpdateUserConfig updates user configuration
func (s *UserService) UpdateUserConfig(userID string, cfg models.UserConfig) (*models.User, error) {
	var u models.User
	if err := database.DB.Where("id = ?", userID).First(&u).Error; err != nil {
		return nil, errors.New("user_not_found")
	}

	u.Config = cfg
	if err := database.DB.Model(&u).Update("config", u.Config).Error; err != nil {
		return nil, err
	}

	return &u, nil
}

// GetUserByID retrieves user by ID
func (s *UserService) GetUserByID(id string) (*models.User, error) {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user_not_found")
		}
		return nil, err
	}
	return &user, nil
}

// DeleteUser deletes user by ID
func (s *UserService) DeleteUser(id string) error {
	return database.DB.Delete(&models.User{}, id).Error
}

// BindWechatByMobile binds WeChat by mobile (authenticated)
func (s *UserService) BindWechatByMobile(userID string, mobile string, wechatUserID *string) (*models.UserWechatTemp, error) {
	// Check if user exists
	var u models.User
	if err := database.DB.Where("id = ?", userID).First(&u).Error; err != nil {
		return nil, errors.New("user_not_found")
	}

	// Use mobile as default wechatUserID if not provided
	actualWechatUserID := mobile
	if wechatUserID != nil && *wechatUserID != "" {
		actualWechatUserID = *wechatUserID
	}

	// Find or create binding record
	var binding models.UserWechatTemp
	err := database.DB.Where("user_id = ?", userID).First(&binding).Error
	if err != nil {
		// Not exist, create new record
		binding = models.UserWechatTemp{
			UserID:       userID,
			WechatUserID: actualWechatUserID,
			WechatMobile: &mobile,
			CreatedAt:    time.Now(),
		}
		if err := database.DB.Create(&binding).Error; err != nil {
			return nil, err
		}
		log.Printf("Created WeChat binding for user %s with mobile %s", userID, mobile)
		return &binding, nil
	}

	// Already exist, update record
	binding.WechatUserID = actualWechatUserID
	binding.WechatMobile = &mobile
	if err := database.DB.Save(&binding).Error; err != nil {
		return nil, err
	}
	log.Printf("Updated WeChat binding for user %s with mobile %s", userID, mobile)
	return &binding, nil
}

// BindWechatByMobilePublic binds WeChat by mobile for public endpoint
func (s *UserService) BindWechatByMobilePublic(userID string, mobile string, wechatUserID *string) (*models.UserWechatTemp, string, error) {
	// Check if user exists
	var u models.User
	if err := database.DB.Where("id = ?", userID).First(&u).Error; err != nil {
		return nil, "", errors.New("user_not_found")
	}

	// Use mobile as default wechatUserID if not provided
	actualWechatUserID := mobile
	if wechatUserID != nil && *wechatUserID != "" {
		actualWechatUserID = *wechatUserID
	}

	// Find or create binding record
	var binding models.UserWechatTemp
	err := database.DB.Where("user_id = ?", userID).First(&binding).Error
	if err != nil {
		// Not exist, create new record
		binding = models.UserWechatTemp{
			UserID:       userID,
			WechatUserID: actualWechatUserID,
			WechatMobile: &mobile,
			CreatedAt:    time.Now(),
		}
		if err := database.DB.Create(&binding).Error; err != nil {
			return nil, "", err
		}
		log.Printf("Created WeChat binding for user %s with mobile %s", userID, mobile)
		return &binding, u.Username, nil
	}

	// Already exist, update record
	binding.WechatUserID = actualWechatUserID
	binding.WechatMobile = &mobile
	if err := database.DB.Save(&binding).Error; err != nil {
		return nil, "", err
	}
	log.Printf("Updated WeChat binding for user %s with mobile %s", userID, mobile)
	return &binding, u.Username, nil
}

// GetWechatBinding retrieves WeChat binding for user
func (s *UserService) GetWechatBinding(userID string) (*models.UserWechatTemp, error) {
	var binding models.UserWechatTemp
	if err := database.DB.Where("user_id = ?", userID).First(&binding).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("binding_not_found")
		}
		return nil, err
	}
	return &binding, nil
}

// GetWechatBindingByUsername retrieves WeChat binding by username
func (s *UserService) GetWechatBindingByUsername(username string) (*models.UserWechatTemp, *models.User, error) {
	// Find user by username
	var u models.User
	if err := database.DB.Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("user_not_found")
		}
		return nil, nil, err
	}

	// Find binding
	var binding models.UserWechatTemp
	if err := database.DB.Where("user_id = ?", u.ID).First(&binding).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &u, nil // User exists but no binding
		}
		return nil, nil, err
	}

	return &binding, &u, nil
}

// CreateUser creates user (legacy method)
func (s *UserService) CreateUser(username, email, password string) (*models.User, error) {
	var existing models.User
	if err := database.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		return nil, errors.New("email already in use")
	}
	if err := database.DB.Where("username = ?", username).First(&existing).Error; err == nil {
		return nil, errors.New("username already in use")
	}

	user := &models.User{
		Username: username,
		Email:    email,
	}
	if err := user.SetPassword(password); err != nil {
		return nil, err
	}

	if err := database.DB.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// UpdateUser updates user (legacy method)
func (s *UserService) UpdateUser(id string, updates map[string]interface{}) (*models.User, error) {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
