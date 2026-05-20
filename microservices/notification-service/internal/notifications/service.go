package notifications

import (
	"notification-service/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

type CreateNotificationInput struct {
	UserID  uint   `json:"user_id" binding:"required"`
	Type    string `json:"type" binding:"required"`
	Message string `json:"message" binding:"required"`
}

func (s *Service) Create(input CreateNotificationInput) (*models.Notification, error) {
	notification := models.Notification{
		UserID:  input.UserID,
		Type:    input.Type,
		Message: input.Message,
		Read:    false,
	}

	if err := s.db.Create(&notification).Error; err != nil {
		return nil, err
	}

	return &notification, nil
}

func (s *Service) ListByUser(userID uint) ([]models.Notification, error) {
	var notifications []models.Notification

	if err := s.db.
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&notifications).Error; err != nil {
		return nil, err
	}

	return notifications, nil
}

func (s *Service) GetByID(userID uint, notificationID uint) (*models.Notification, error) {
	var notification models.Notification

	if err := s.db.
		Where("id = ? AND user_id = ?", notificationID, userID).
		First(&notification).Error; err != nil {
		return nil, err
	}

	return &notification, nil
}

func (s *Service) MarkAsRead(userID uint, notificationID uint) (*models.Notification, error) {
	var notification models.Notification

	if err := s.db.
		Where("id = ? AND user_id = ?", notificationID, userID).
		First(&notification).Error; err != nil {
		return nil, err
	}

	notification.Read = true

	if err := s.db.Save(&notification).Error; err != nil {
		return nil, err
	}

	return &notification, nil
}

func (s *Service) MarkAllAsRead(userID uint) error {
	return s.db.
		Model(&models.Notification{}).
		Where("user_id = ? AND read = ?", userID, false).
		Update("read", true).Error
}