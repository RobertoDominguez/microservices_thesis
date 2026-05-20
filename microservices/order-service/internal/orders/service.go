package orders

import (
	"errors"
	"time"

	inventoryclient "order-service/internal/clients/inventorygrpc"
	productclient "order-service/internal/clients/products"
	"order-service/internal/events"
	
	"order-service/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db              *gorm.DB
	productClient   *productclient.Client
	inventoryClient *inventoryclient.Client
	eventPublisher  *events.Publisher
}

func NewService(
	db *gorm.DB,
	productClient *productclient.Client,
	inventoryClient *inventoryclient.Client,
	eventPublisher *events.Publisher,
) *Service {
	return &Service{
		db:              db,
		productClient:   productClient,
		inventoryClient: inventoryClient,
		eventPublisher:  eventPublisher,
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
	reservedItems := make([]CreateOrderItemInput, 0)

	err := s.db.Transaction(func(tx *gorm.DB) error {
		total := 0.0
		orderItems := make([]models.OrderItem, 0, len(input.Items))

		for _, item := range input.Items {
			product, err := s.productClient.GetProduct(item.ProductID)
			if err != nil {
				return err
			}

			if _, err := s.inventoryClient.Reserve(item.ProductID, item.Quantity); err != nil {
				return err
			}

			reservedItems = append(reservedItems, item)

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

		return tx.Create(&order).Error
	})

	if err != nil {
		for _, item := range reservedItems {
			_, _ = s.inventoryClient.Release(item.ProductID, item.Quantity)
		}

		return nil, err
	}

	if err := s.db.Preload("Items").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	_ = s.eventPublisher.PublishOrderEvent(events.OrderEvent{
		EventType: "created",
		OrderID:   order.ID,
		UserID:    userID,
		Status:    order.Status,
		Message:   "Your order has been created and stock has been reserved",
		CreatedAt: time.Now(),
	})

	return &order, nil
}

func (s *Service) ListByUser(userID uint) ([]models.Order, error) {
	var orders []models.Order

	if err := s.db.
		Preload("Items").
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
		Preload("Items").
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
			if err := s.inventoryClient.Commit(item.ProductID, item.Quantity); err != nil {
				return err
			}
		}

		order.Status = "completed"

		return tx.Save(&order).Error
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Items").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	_ = s.eventPublisher.PublishOrderEvent(events.OrderEvent{
		EventType: "completed",
		OrderID:   order.ID,
		UserID:    userID,
		Status:    order.Status,
		Message:   "Your order has been completed successfully",
		CreatedAt: time.Now(),
	})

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
			if _, err := s.inventoryClient.Release(item.ProductID, item.Quantity); err != nil {
				return err
			}
		}

		order.Status = "cancelled"

		return tx.Save(&order).Error
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Items").First(&order, order.ID).Error; err != nil {
		return nil, err
	}

	_ = s.eventPublisher.PublishOrderEvent(events.OrderEvent{
		EventType: "cancelled",
		OrderID:   order.ID,
		UserID:    userID,
		Status:    order.Status,
		Message:   "Your order has been cancelled and reserved stock was released",
		CreatedAt: time.Now(),
	})

	return &order, nil
}