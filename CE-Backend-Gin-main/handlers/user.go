package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"saas-backend-gin/database"
	"saas-backend-gin/models"
	"saas-backend-gin/services"
	"saas-backend-gin/services/auth"
	"saas-backend-gin/utils"
)

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	DeviceID string `json:"deviceId"`
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	DeviceID string `json:"deviceId"`
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
	DeviceID     string `json:"deviceId"`
}

type logoutReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
	DeviceID     string `json:"deviceId"`
}

const (
	accessTokenTTLSeconds  = 7 * 24 * 60 * 60
	refreshTokenTTLSeconds = 30 * 24 * 60 * 60
)

func resolveDeviceID(provided, ua, ip string) string {
	if provided != "" {
		return provided
	}
	h := sha256.Sum256([]byte(ua + "|" + ip))
	return hex.EncodeToString(h[:12])
}

// Register 用户注册
// @Summary 用户注册
// @Description 创建新用户账户
// @Tags auth
// @Accept json
// @Produce json
// @Param user body registerReq true "用户信息"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 409 {object} object
// @Failure 500 {object} object
// @Router /register [post]
func Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetUserService()
	u, err := svc.RegisterUser(services.RegisterRequest{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch err.Error() {
		case "email_already_exists":
			utils.ErrorFrom(c, utils.ErrResponseEmailExists)
		case "username_already_exists":
			utils.ErrorFrom(c, utils.ErrResponseUsernameExists)
		default:
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建用户失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}

	authSvc := auth.GetAuthService()
	deviceID := resolveDeviceID(req.DeviceID, c.GetHeader("User-Agent"), c.ClientIP())
	accessToken, refreshToken, err := authSvc.IssueTokens(u.ID, deviceID, c.GetHeader("User-Agent"), c.ClientIP())
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInternalServer, "发放令牌失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.Created(c, gin.H{
		"user":               u,
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"expires_in":         accessTokenTTLSeconds,
		"refresh_expires_in": refreshTokenTTLSeconds,
	})
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body loginReq true "登录凭据"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 401 {object} object
// @Failure 500 {object} object
// @Router /login [post]
func Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetUserService()
	u, err := svc.LoginUser(services.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		switch err.Error() {
		case "user_not_found":
			utils.ErrorFrom(c, utils.ErrResponseUserNotFound)
		case "incorrect_password":
			utils.ErrorFrom(c, utils.ErrResponseIncorrectPassword)
		default:
			errResp := utils.NewErrorResponse(utils.ErrInternalServer, "登录失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}

	authSvc := auth.GetAuthService()
	deviceID := resolveDeviceID(req.DeviceID, c.GetHeader("User-Agent"), c.ClientIP())
	accessToken, refreshToken, err := authSvc.IssueTokens(u.ID, deviceID, c.GetHeader("User-Agent"), c.ClientIP())
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInternalServer, "发放令牌失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{
		"user":               u,
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"expires_in":         accessTokenTTLSeconds,
		"refresh_expires_in": refreshTokenTTLSeconds,
	})
}

// RefreshToken 刷新访问令牌
// @Summary 刷新访问令牌
// @Tags auth
// @Accept json
// @Produce json
// @Param body body refreshReq true "刷新令牌"
// @Success 200 {object} object
// @Failure 401 {object} object
// @Router /auth/refresh [post]
func RefreshToken(c *gin.Context) {
	var req refreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	authSvc := auth.GetAuthService()
	deviceID := resolveDeviceID(req.DeviceID, c.GetHeader("User-Agent"), c.ClientIP())
	accessToken, refreshToken, err := authSvc.RefreshTokens(req.RefreshToken, deviceID, c.GetHeader("User-Agent"), c.ClientIP())
	if err != nil {
		switch err.Error() {
		case "refresh_not_found", "device_mismatch", "device_required":
			errResp := utils.NewErrorResponse(utils.ErrInvalidToken, "刷新令牌无效或已过期")
			utils.ErrorFrom(c, errResp)
		default:
			errResp := utils.NewErrorResponse(utils.ErrInternalServer, "刷新令牌失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}

	utils.OK(c, gin.H{
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"expires_in":         accessTokenTTLSeconds,
		"refresh_expires_in": refreshTokenTTLSeconds,
	})
}

// Logout 登出并吊销刷新令牌
// @Summary 用户登出
// @Tags auth
// @Accept json
// @Produce json
// @Param body body logoutReq true "刷新令牌"
// @Success 200 {object} object
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	var req logoutReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	authSvc := auth.GetAuthService()
	if err := authSvc.Logout(req.RefreshToken); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInternalServer, "登出失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"message": "logged out"})
}

// GetProfile 获取用户资料
// @Summary 获取用户资料
// @Description 获取当前登录用户的资料
// @Tags user
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /profile [get]
func GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := userID.(string)

	svc := services.GetUserService()
	u, err := svc.GetUserProfile(id)
	if err != nil {
		switch err.Error() {
		case "user_not_found":
			utils.ErrorFrom(c, utils.ErrResponseUserNotFound)
		default:
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取用户资料失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}
	utils.OK(c, gin.H{"user": u})
}

type updateReq struct {
	Username        *string `json:"username"`
	Email           *string `json:"email"`
	Password        *string `json:"password"`
	CurrentPassword string  `json:"currentPassword" binding:"required"`
}

// UpdateProfile 更新用户资料
// @Summary 更新用户资料
// @Description 更新当前登录用户的资料
// @Tags user
// @Accept json
// @Produce json
// @Security Bearer
// @Param user body updateReq true "更新信息"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /profile [put]
func UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := userID.(string)
	var req updateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetUserService()
	u, err := svc.UpdateUserProfile(id, services.UpdateProfileRequest{
		Username:        req.Username,
		Email:           req.Email,
		Password:        req.Password,
		CurrentPassword: req.CurrentPassword,
	})
	if err != nil {
		switch err.Error() {
		case "user_not_found":
			utils.ErrorFrom(c, utils.ErrResponseUserNotFound)
		case "incorrect_password":
			utils.ErrorFrom(c, utils.ErrResponseIncorrectPassword)
		case "email_already_exists":
			utils.ErrorFrom(c, utils.ErrResponseEmailExists)
		case "username_already_exists":
			utils.ErrorFrom(c, utils.ErrResponseUsernameExists)
		default:
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新用户信息失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}
	utils.OK(c, gin.H{"user": u})
}

// UpdateUserConfig 更新用户配置项
// @Summary 更新用户配置项
// @Description 更新当前登录用户的配置项
// @Tags user
// @Accept json
// @Produce json
// @Security Bearer
// @Param user body updateConfig true "更新信息"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /profile/config [put]
func UpdateUserConfig(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := userID.(string)
	var u models.User
	if err := database.DB.Where("id = ?", id).First(&u).Error; err != nil {
		errResp := utils.ErrResponseUserNotFound
		utils.ErrorFrom(c, errResp)
		return
	}
	var req models.UserConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}
	u.Config = req
	if err := database.DB.Model(&u).Update("config", u.Config).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新用户配置失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}
	utils.OK(c, gin.H{"user": u})
}

// GetUserByID 根据ID获取用户
// @Summary 根据ID获取用户
// @Description 根据用户ID获取用户信息
// @Tags user
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "用户ID"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Router /users/{id} [get]
func GetUserByID(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")
	if !utils.CheckUserAuthorization(c, userID.(string), id) {
		return
	}
	var u models.User
	if err := database.DB.Where("id = ?", id).First(&u).Error; err != nil {
		errResp := utils.ErrResponseUserNotFound
		utils.ErrorFrom(c, errResp)
		return
	}
	utils.OK(c, gin.H{"user": u})
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 根据ID删除用户
// @Tags user
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "用户ID"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")
	if !utils.CheckUserAuthorization(c, userID.(string), id) {
		return
	}
	if err := database.DB.Where("id = ?", id).Delete(&models.User{}).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "删除用户失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}
	utils.OK(c, gin.H{"deleted": true})
}

type bindWechatReq struct {
	Mobile       string  `json:"mobile" binding:"required"`
	WechatUserID *string `json:"wechatUserId"` // 可选,如果知道 wechat userid 可以直接填
}

type bindWechatByUsernameReq struct {
	Username     string  `json:"username" binding:"required"`
	Mobile       string  `json:"mobile" binding:"required"`
	WechatUserID *string `json:"wechatUserId"` // 可选,如果知道 wechat userid 可以直接填
}

// BindWechatByMobile 通过手机号绑定企业微信（测试接口）
// @Summary 绑定企业微信手机号（测试）
// @Description 临时测试接口：通过手机号绑定企业微信通知,方便内测时不需要查询企业微信后台
// @Tags test
// @Accept json
// @Produce json
// @Security Bearer
// @Param bind body bindWechatReq true "绑定信息"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /test/bind-wechat [post]
func BindWechatByMobile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := userID.(string)

	var req bindWechatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	// 检查用户是否存在
	var u models.User
	if err := database.DB.Where("id = ?", id).First(&u).Error; err != nil {
		errResp := utils.ErrResponseUserNotFound
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	// 如果没有提供 wechatUserId,使用手机号作为默认值
	wechatUserID := req.Mobile
	if req.WechatUserID != nil && *req.WechatUserID != "" {
		wechatUserID = *req.WechatUserID
	}

	// 查找或创建绑定记录
	var binding models.UserWechatTemp
	err := database.DB.Where("user_id = ?", id).First(&binding).Error
	if err != nil {
		// 不存在,创建新记录
		binding = models.UserWechatTemp{
			UserID:       id,
			WechatUserID: wechatUserID,
			WechatMobile: &req.Mobile,
			CreatedAt:    time.Now(),
		}
		if err := database.DB.Create(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Created WeChat binding for user %s with mobile %s", id, req.Mobile)
		utils.OK(c, gin.H{
			"message": "绑定成功",
			"binding": binding,
		})
	} else {
		// 已存在,更新记录
		binding.WechatUserID = wechatUserID
		binding.WechatMobile = &req.Mobile
		if err := database.DB.Save(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Updated WeChat binding for user %s with mobile %s", id, req.Mobile)
		utils.OK(c, gin.H{
			"message": "更新绑定成功",
			"binding": binding,
		})
	}
}

// GetWechatBinding 获取当前用户的微信绑定信息
// @Summary 获取微信绑定信息（测试）
// @Description 查询当前用户的企业微信绑定信息
// @Tags test
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /test/wechat-binding [get]
func GetWechatBinding(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := userID.(string)

	var binding models.UserWechatTemp
	if err := database.DB.Where("user_id = ?", id).First(&binding).Error; err != nil {
		utils.Message(c, 404, "未找到绑定信息")
		return
	}

	utils.OK(c, gin.H{
		"message": "查询成功",
		"binding": binding,
	})
}

// BindWechatByUserID 通过用户ID绑定企业微信（公共测试接口）
// @Summary 绑定企业微信手机号（测试-无需认证）
// @Description 临时测试接口：通过用户ID和手机号绑定企业微信通知,无需认证
// @Tags test
// @Accept json
// @Produce json
// @Param userId path string true "用户ID"
// @Param bind body bindWechatReq true "绑定信息"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /test/bind-wechat/{userId} [post]
func BindWechatByUserID(c *gin.Context) {
	id := c.Param("userId")

	var req bindWechatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 检查用户是否存在
	var u models.User
	if err := database.DB.Where("id = ?", id).First(&u).Error; err != nil {
		errResp := utils.ErrResponseUserNotFound
		utils.ErrorFrom(c, errResp)
		return
	}

	// 如果没有提供 wechatUserId,使用手机号作为默认值
	wechatUserID := req.Mobile
	if req.WechatUserID != nil && *req.WechatUserID != "" {
		wechatUserID = *req.WechatUserID
	}

	// 查找或创建绑定记录
	var binding models.UserWechatTemp
	err := database.DB.Where("user_id = ?", id).First(&binding).Error
	if err != nil {
		// 不存在,创建新记录
		binding = models.UserWechatTemp{
			UserID:       id,
			WechatUserID: wechatUserID,
			WechatMobile: &req.Mobile,
			CreatedAt:    time.Now(),
		}
		if err := database.DB.Create(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Created WeChat binding for user %s with mobile %s", id, req.Mobile)
		utils.OK(c, gin.H{
			"message": "绑定成功",
			"binding": binding,
		})
	} else {
		// 已存在,更新记录
		binding.WechatUserID = wechatUserID
		binding.WechatMobile = &req.Mobile
		if err := database.DB.Save(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Updated WeChat binding for user %s with mobile %s", id, req.Mobile)
		utils.OK(c, gin.H{
			"message": "更新绑定成功",
			"binding": binding,
		})
	}
}

// GetWechatBindingByUserID 获取指定用户的微信绑定信息（公共测试接口）
// @Summary 获取微信绑定信息（测试-无需认证）
// @Description 查询指定用户的企业微信绑定信息,无需认证
// @Tags test
// @Accept json
// @Produce json
// @Param userId path string true "用户ID"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /test/wechat-binding/{userId} [get]
func GetWechatBindingByUserID(c *gin.Context) {
	id := c.Param("userId")

	var binding models.UserWechatTemp
	if err := database.DB.Where("user_id = ?", id).First(&binding).Error; err != nil {
		utils.Message(c, 404, "未找到绑定信息")
		return
	}

	utils.OK(c, gin.H{
		"message": "查询成功",
		"binding": binding,
	})
}

// BindWechatByUsername 通过用户名绑定企业微信（公共测试接口）
// @Summary 通过用户名绑定企业微信（测试-无需认证）
// @Description 临时测试接口：通过用户名和手机号绑定企业微信通知,无需认证
// @Tags test
// @Accept json
// @Produce json
// @Param bind body bindWechatByUsernameReq true "绑定信息"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /test/bind-wechat-by-username [post]
func BindWechatByUsername(c *gin.Context) {
	var req bindWechatByUsernameReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 通过用户名查找用户
	var u models.User
	if err := database.DB.Where("username = ?", req.Username).First(&u).Error; err != nil {
		utils.Message(c, 404, "未找到用户名: "+req.Username)
		return
	}

	// 如果没有提供 wechatUserId,使用手机号作为默认值
	wechatUserID := req.Mobile
	if req.WechatUserID != nil && *req.WechatUserID != "" {
		wechatUserID = *req.WechatUserID
	}

	// 查找或创建绑定记录
	var binding models.UserWechatTemp
	err := database.DB.Where("user_id = ?", u.ID).First(&binding).Error
	if err != nil {
		// 不存在,创建新记录
		binding = models.UserWechatTemp{
			UserID:       u.ID,
			WechatUserID: wechatUserID,
			WechatMobile: &req.Mobile,
			CreatedAt:    time.Now(),
		}
		if err := database.DB.Create(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Created WeChat binding for user %s (username: %s) with mobile %s", u.ID, req.Username, req.Mobile)
		utils.OK(c, gin.H{
			"message":  "绑定成功",
			"userId":   u.ID,
			"username": u.Username,
			"binding":  binding,
		})
	} else {
		// 已存在,更新记录
		binding.WechatUserID = wechatUserID
		binding.WechatMobile = &req.Mobile
		if err := database.DB.Save(&binding).Error; err != nil {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新绑定失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}
		log.Printf("Updated WeChat binding for user %s (username: %s) with mobile %s", u.ID, req.Username, req.Mobile)
		utils.OK(c, gin.H{
			"message":  "更新绑定成功",
			"userId":   u.ID,
			"username": u.Username,
			"binding":  binding,
		})
	}
}

// GetWechatBindingByUsername 通过用户名获取微信绑定信息（公共测试接口）
// @Summary 通过用户名获取微信绑定信息（测试-无需认证）
// @Description 查询指定用户名的企业微信绑定信息,无需认证
// @Tags test
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /test/wechat-binding-by-username/{username} [get]
func GetWechatBindingByUsername(c *gin.Context) {
	username := c.Param("username")

	// 通过用户名查找用户
	var u models.User
	if err := database.DB.Where("username = ?", username).First(&u).Error; err != nil {
		utils.Message(c, 404, "用户不存在")
		return
	}

	// 查找绑定信息
	var binding models.UserWechatTemp
	if err := database.DB.Where("user_id = ?", u.ID).First(&binding).Error; err != nil {
		utils.OK(c, gin.H{
			"message":  "未找到绑定信息",
			"userId":   u.ID,
			"username": u.Username,
			"binding":  nil,
		})
		return
	}

	utils.OK(c, gin.H{
		"message":  "查询成功",
		"userId":   u.ID,
		"username": u.Username,
		"binding":  binding,
	})
}
