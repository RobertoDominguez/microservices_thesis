package inventory

import (
	"errors"

	"inventory-service/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type CreateInventoryInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	SellerID  uint `json:"seller_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"gte=0"`
}

type UpdateInventoryInput struct {
	Quantity int `json:"quantity" binding:"required,gte=0"`
}

type StockOperationInput struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type InventoryResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	SellerID  uint `json:"seller_id"`
	Quantity  int  `json:"quantity"`
	Reserved  int  `json:"reserved"`
	Available int  `json:"available"`
}

func (s *Service) List() ([]InventoryResponse, error) {
	var inventories []models.Inventory

	if err := s.db.Order("id DESC").Find(&inventories).Error; err != nil {
		return nil, err
	}

	responses := make([]InventoryResponse, 0, len(inventories))
	for _, item := range inventories {
		responses = append(responses, toResponse(item))
	}

	return responses, nil
}

func (s *Service) ListBySeller(sellerID uint) ([]InventoryResponse, error) {
	var inventories []models.Inventory

	if err := s.db.Where("seller_id = ?", sellerID).Order("id DESC").Find(&inventories).Error; err != nil {
		return nil, err
	}

	responses := make([]InventoryResponse, 0, len(inventories))
	for _, item := range inventories {
		responses = append(responses, toResponse(item))
	}

	return responses, nil
}

func (s *Service) GetByProductID(productID uint) (*InventoryResponse, error) {
	var inventory models.Inventory

	if err := s.db.Where("product_id = ?", productID).First(&inventory).Error; err != nil {
		return nil, err
	}

	response := toResponse(inventory)
	return &response, nil
}

func (s *Service) CreateOrUpdate(input CreateInventoryInput) (*InventoryResponse, error) {
	var inventory models.Inventory

	err := s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("product_id = ?", input.ProductID).First(&inventory).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			inventory = models.Inventory{
				ProductID: input.ProductID,
				SellerID:  input.SellerID,
				Quantity:  input.Quantity,
				Reserved:  0,
			}
			return tx.Create(&inventory).Error
		}

		if err != nil {
			return err
		}

		if inventory.SellerID != input.SellerID {
			return errors.New("inventory belongs to another seller")
		}

		if input.Quantity < inventory.Reserved {
			return errors.New("quantity cannot be lower than reserved stock")
		}

		inventory.Quantity = input.Quantity
		return tx.Save(&inventory).Error
	})

	if err != nil {
		return nil, err
	}

	response := toResponse(inventory)
	return &response, nil
}

func (s *Service) UpdateQuantity(sellerID uint, productID uint, input UpdateInventoryInput) (*InventoryResponse, error) {
	var inventory models.Inventory

	if err := s.db.Where("product_id = ? AND seller_id = ?", productID, sellerID).First(&inventory).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("inventory not found or product does not belong to seller")
		}
		return nil, err
	}

	if input.Quantity < inventory.Reserved {
		return nil, errors.New("quantity cannot be lower than reserved stock")
	}

	inventory.Quantity = input.Quantity

	if err := s.db.Save(&inventory).Error; err != nil {
		return nil, err
	}

	response := toResponse(inventory)
	return &response, nil
}

func (s *Service) ReserveBySeller(sellerID uint, productID uint, input StockOperationInput) (*InventoryResponse, error) {
	return s.reserve(productID, input.Quantity, &sellerID)
}

func (s *Service) ReleaseBySeller(sellerID uint, productID uint, input StockOperationInput) (*InventoryResponse, error) {
	return s.release(productID, input.Quantity, &sellerID)
}

func (s *Service) Reserve(productID uint, input StockOperationInput) (*InventoryResponse, error) {
	return s.reserve(productID, input.Quantity, nil)
}

func (s *Service) Release(productID uint, input StockOperationInput) (*InventoryResponse, error) {
	return s.release(productID, input.Quantity, nil)
}

func (s *Service) Commit(productID uint, input StockOperationInput) error {
	if input.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("product_id = ?", productID).
			First(&inventory).Error; err != nil {
			return err
		}

		if inventory.Reserved < input.Quantity {
			return errors.New("reserved stock is lower than requested quantity")
		}

		inventory.Reserved -= input.Quantity
		inventory.Quantity -= input.Quantity

		if inventory.Quantity < 0 {
			return errors.New("inventory quantity cannot be negative")
		}

		return tx.Save(&inventory).Error
	})
}

func (s *Service) reserve(productID uint, quantity int, sellerID *uint) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		query := tx.Set("gorm:query_option", "FOR UPDATE").Where("product_id = ?", productID)
		if sellerID != nil {
			query = query.Where("seller_id = ?", *sellerID)
		}

		if err := query.First(&inventory).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("inventory not found or product does not belong to seller")
			}
			return err
		}

		available := inventory.Quantity - inventory.Reserved
		if available < quantity {
			return errors.New("not enough stock available")
		}

		inventory.Reserved += quantity

		if err := tx.Save(&inventory).Error; err != nil {
			return err
		}

		response = toResponse(inventory)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *Service) release(productID uint, quantity int, sellerID *uint) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		query := tx.Set("gorm:query_option", "FOR UPDATE").Where("product_id = ?", productID)
		if sellerID != nil {
			query = query.Where("seller_id = ?", *sellerID)
		}

		if err := query.First(&inventory).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("inventory not found or product does not belong to seller")
			}
			return err
		}

		if inventory.Reserved < quantity {
			return errors.New("release quantity cannot be greater than reserved stock")
		}

		inventory.Reserved -= quantity

		if err := tx.Save(&inventory).Error; err != nil {
			return err
		}

		response = toResponse(inventory)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &response, nil
}

func toResponse(inventory models.Inventory) InventoryResponse {
	return InventoryResponse{
		ID:        inventory.ID,
		ProductID: inventory.ProductID,
		SellerID:  inventory.SellerID,
		Quantity:  inventory.Quantity,
		Reserved:  inventory.Reserved,
		Available: inventory.Quantity - inventory.Reserved,
	}
}