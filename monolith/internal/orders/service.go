package orders

import (
	"errors"

	"ecommerce-monolith/internal/inventory"
	"ecommerce-monolith/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db               *gorm.DB
	inventoryService *inventory.Service
}

func NewService(db *gorm.DB, inventoryService *inventory.Service) *Service {
	return &Service{
		db:               db,
		inventoryService: inventoryService,
	}
}

type CreateOrderInput struct {
	Items []CreateOrderItemInput `json:"items" binding:"required,min=1"`
}

type CreateOrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

func (s *Service) Create(userID uint, input CreateOrderInput) (*models.Order, error) {
	var order models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		total := 0.0
		orderItems := make([]models.OrderItem, 0, len(input.Items))

		for _, item := range input.Items {
			var product models.Product

			if err := tx.First(&product, item.ProductID).Error; err != nil {
				return errors.New("product not found")
			}

			if _, err := s.inventoryService.Reserve(item.ProductID, inventory.StockOperationInput{
				Quantity: item.Quantity,
			}); err != nil {
				return err
			}

			total += product.Price * float64(item.Quantity)

			orderItems = append(orderItems, models.OrderItem{
				ProductID: product.ID,
				Quantity:  item.Quantity,
				Price:     product.Price,
			})
		}

		order = models.Order{
			UserID: userID,
			Status: "created",
			Total:  total,
			Items:  orderItems,
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		notification := models.Notification{
			UserID:  userID,
			Type:   "OrderCreated",
			Message: "Your order has been created and stock has been reserved",
			Read:   false,
		}

		if err := tx.Create(&notification).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		for _, item := range input.Items {
			_, _ = s.inventoryService.Release(item.ProductID, inventory.StockOperationInput{
				Quantity: item.Quantity,
			})
		}

		return nil, err
	}

	if err := s.db.Preload("Items.Product").Preload("User").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *Service) ListByUser(userID uint) ([]models.Order, error) {
	var orders []models.Order

	if err := s.db.
		Preload("Items.Product").
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *Service) GetByID(userID uint, orderID uint) (*models.Order, error) {
	var order models.Order

	if err := s.db.
		Preload("Items.Product").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *Service) Complete(userID uint, orderID uint) (*models.Order, error) {
	var order models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Preload("Items").
			Where("id = ? AND user_id = ?", orderID, userID).
			First(&order).Error; err != nil {
			return err
		}

		if order.Status == "completed" {
			return errors.New("order already completed")
		}

		if order.Status == "cancelled" {
			return errors.New("cancelled orders cannot be completed")
		}

		if order.Status != "created" {
			return errors.New("order cannot be completed from current status")
		}

		for _, item := range order.Items {
			if err := s.inventoryService.Commit(item.ProductID, item.Quantity); err != nil {
				return err
			}
		}

		order.Status = "completed"

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		notification := models.Notification{
			UserID:  userID,
			Type:   "OrderCompleted",
			Message: "Your order has been completed successfully",
			Read:   false,
		}

		if err := tx.Create(&notification).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Items.Product").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *Service) Cancel(userID uint, orderID uint) (*models.Order, error) {
	var order models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Preload("Items").
			Where("id = ? AND user_id = ?", orderID, userID).
			First(&order).Error; err != nil {
			return err
		}

		if order.Status == "cancelled" {
			return errors.New("order already cancelled")
		}

		if order.Status == "completed" {
			return errors.New("completed orders cannot be cancelled")
		}

		if order.Status != "created" {
			return errors.New("order cannot be cancelled from current status")
		}

		for _, item := range order.Items {
			if _, err := s.inventoryService.Release(item.ProductID, inventory.StockOperationInput{
				Quantity: item.Quantity,
			}); err != nil {
				return err
			}
		}

		order.Status = "cancelled"

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		notification := models.Notification{
			UserID:  userID,
			Type:   "OrderCancelled",
			Message: "Your order has been cancelled and reserved stock was released",
			Read:   false,
		}

		if err := tx.Create(&notification).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Items.Product").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	return &order, nil
}