package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"saas-backend-gin/config"
	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// AuthService handles token issuance, refresh, and revocation.
type AuthService struct{}

var authServiceInstance *AuthService

func GetAuthService() *AuthService {
	if authServiceInstance == nil {
		authServiceInstance = &AuthService{}
	}
	return authServiceInstance
}

// TTL settings.
const (
	accessTokenTTL  = 7 * 24 * time.Hour
	refreshTokenTTL = 30 * 24 * time.Hour
)

// IssueTokens issues access and refresh tokens and persists refresh state.
func (s *AuthService) IssueTokens(userID, deviceID, userAgent, ip string) (string, string, error) {
	now := time.Now()

	if err := s.revokeExistingForDevice(userID, deviceID, now); err != nil {
		return "", "", err
	}

	refreshID := uuid.NewString()
	refreshPlain := uuid.NewString()
	refreshHash := hashToken(refreshPlain)

	rt := models.RefreshToken{
		ID:        refreshID,
		UserID:    userID,
		TokenHash: refreshHash,
		DeviceID:  deviceID,
		UserAgent: userAgent,
		IP:        ip,
		ExpiresAt: now.Add(refreshTokenTTL),
	}
	if err := database.DB.Create(&rt).Error; err != nil {
		return "", "", err
	}

	access, err := generateAccessToken(userID)
	if err != nil {
		return "", "", err
	}

	return access, refreshPlain, nil
}

// RefreshTokens validates and rotates refresh token, returning new access/refresh pair.
func (s *AuthService) RefreshTokens(refreshToken, deviceID, userAgent, ip string) (string, string, error) {
	hash := hashToken(refreshToken)
	var rt models.RefreshToken

	now := time.Now()
	if err := database.DB.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hash, now).First(&rt).Error; err != nil {
		return "", "", errors.New("refresh_not_found")
	}

	if rt.DeviceID != "" && deviceID != "" && rt.DeviceID != deviceID {
		return "", "", errors.New("device_mismatch")
	}
	if rt.DeviceID != "" && deviceID == "" {
		return "", "", errors.New("device_required")
	}

	// Rotate: revoke old, create new
	revokedAt := now
	newID := uuid.NewString()
	newPlain := uuid.NewString()
	newHash := hashToken(newPlain)

	rotatedTo := newID
	rotatedFrom := rt.ID

	newRecord := models.RefreshToken{
		ID:          newID,
		UserID:      rt.UserID,
		TokenHash:   newHash,
		DeviceID:    pickDeviceID(deviceID, rt.DeviceID),
		UserAgent:   userAgent,
		IP:          ip,
		ExpiresAt:   now.Add(refreshTokenTTL),
		RotatedFrom: &rotatedFrom,
	}

	tx := database.DB.Begin()
	if err := tx.Create(&newRecord).Error; err != nil {
		tx.Rollback()
		return "", "", err
	}
	if err := tx.Model(&models.RefreshToken{}).Where("id = ?", rt.ID).Updates(map[string]interface{}{
		"revoked_at": revokedAt,
		"rotated_to": rotatedTo,
	}).Error; err != nil {
		tx.Rollback()
		return "", "", err
	}
	if err := tx.Commit().Error; err != nil {
		return "", "", err
	}

	access, err := generateAccessToken(rt.UserID)
	if err != nil {
		return "", "", err
	}

	return access, newPlain, nil
}

// Logout revokes the provided refresh token (if valid).
func (s *AuthService) Logout(refreshToken string) error {
	hash := hashToken(refreshToken)
	now := time.Now()
	return database.DB.Model(&models.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", hash).
		Update("revoked_at", now).Error
}

func (s *AuthService) revokeExistingForDevice(userID, deviceID string, revokedAt time.Time) error {
	if deviceID == "" {
		return nil
	}
	return database.DB.Model(&models.RefreshToken{}).
		Where("user_id = ? AND device_id = ? AND revoked_at IS NULL", userID, deviceID).
		Update("revoked_at", revokedAt).Error
}

func generateAccessToken(userID string) (string, error) {
	cfg := config.LoadConfig()
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(accessTokenTTL).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(cfg.JWTSecret))
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func pickDeviceID(current, stored string) string {
	if current != "" {
		return current
	}
	return stored
}
