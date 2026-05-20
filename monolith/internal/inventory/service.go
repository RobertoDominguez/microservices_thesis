package inventory

import (
	"errors"

	"ecommerce-monolith/internal/models"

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

type UpdateInventoryInput struct {
	Quantity int `json:"quantity" binding:"required,gte=0"`
}

type StockOperationInput struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type InventoryResponse struct {
	ID        uint           `json:"id"`
	ProductID uint           `json:"product_id"`
	Quantity  int            `json:"quantity"`
	Reserved  int            `json:"reserved"`
	Available int            `json:"available"`
	Product   models.Product `json:"product"`
}

func (s *Service) List() ([]InventoryResponse, error) {
	var inventories []models.Inventory

	if err := s.db.Preload("Product").Preload("Product.Seller").Order("id DESC").Find(&inventories).Error; err != nil {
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

	if err := s.db.
		Preload("Product").
		Preload("Product.Seller").
		Joins("JOIN products ON products.id = inventories.product_id").
		Where("products.seller_id = ?", sellerID).
		Order("inventories.id DESC").
		Find(&inventories).Error; err != nil {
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

	if err := s.db.
		Preload("Product").
		Preload("Product.Seller").
		Where("product_id = ?", productID).
		First(&inventory).Error; err != nil {
		return nil, err
	}

	response := toResponse(inventory)
	return &response, nil
}

func (s *Service) UpdateQuantity(sellerID uint, productID uint, input UpdateInventoryInput) (*InventoryResponse, error) {
	var inventory models.Inventory

	if err := s.db.
		Preload("Product").
		Preload("Product.Seller").
		Joins("JOIN products ON products.id = inventories.product_id").
		Where("inventories.product_id = ? AND products.seller_id = ?", productID, sellerID).
		First(&inventory).Error; err != nil {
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

	if err := s.db.
		Preload("Product").
		Preload("Product.Seller").
		First(&inventory, inventory.ID).Error; err != nil {
		return nil, err
	}

	response := toResponse(inventory)
	return &response, nil
}

func (s *Service) ReserveBySeller(sellerID uint, productID uint, input StockOperationInput) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Preload("Product").
			Preload("Product.Seller").
			Joins("JOIN products ON products.id = inventories.product_id").
			Where("inventories.product_id = ? AND products.seller_id = ?", productID, sellerID).
			First(&inventory).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("inventory not found or product does not belong to seller")
			}

			return err
		}

		available := inventory.Quantity - inventory.Reserved
		if available < input.Quantity {
			return errors.New("not enough stock available")
		}

		inventory.Reserved += input.Quantity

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

func (s *Service) ReleaseBySeller(sellerID uint, productID uint, input StockOperationInput) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Preload("Product").
			Preload("Product.Seller").
			Joins("JOIN products ON products.id = inventories.product_id").
			Where("inventories.product_id = ? AND products.seller_id = ?", productID, sellerID).
			First(&inventory).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("inventory not found or product does not belong to seller")
			}

			return err
		}

		if inventory.Reserved < input.Quantity {
			return errors.New("release quantity cannot be greater than reserved stock")
		}

		inventory.Reserved -= input.Quantity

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

// Reserve se usa internamente por el módulo de órdenes.
// No valida seller porque el customer no llama directamente este método.
func (s *Service) Reserve(productID uint, input StockOperationInput) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Preload("Product").
			Preload("Product.Seller").
			Where("product_id = ?", productID).
			First(&inventory).Error; err != nil {
			return err
		}

		available := inventory.Quantity - inventory.Reserved
		if available < input.Quantity {
			return errors.New("not enough stock available")
		}

		inventory.Reserved += input.Quantity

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

// Release se usa internamente por el módulo de órdenes.
func (s *Service) Release(productID uint, input StockOperationInput) (*InventoryResponse, error) {
	var response InventoryResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Preload("Product").
			Preload("Product.Seller").
			Where("product_id = ?", productID).
			First(&inventory).Error; err != nil {
			return err
		}

		if inventory.Reserved < input.Quantity {
			return errors.New("release quantity cannot be greater than reserved stock")
		}

		inventory.Reserved -= input.Quantity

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

// Commit se usa internamente al completar una orden.
func (s *Service) Commit(productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var inventory models.Inventory

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("product_id = ?", productID).
			First(&inventory).Error; err != nil {
			return err
		}

		if inventory.Reserved < quantity {
			return errors.New("reserved stock is lower than requested quantity")
		}

		inventory.Reserved -= quantity
		inventory.Quantity -= quantity

		if inventory.Quantity < 0 {
			return errors.New("inventory quantity cannot be negative")
		}

		return tx.Save(&inventory).Error
	})
}

func toResponse(inventory models.Inventory) InventoryResponse {
	return InventoryResponse{
		ID:        inventory.ID,
		ProductID: inventory.ProductID,
		Quantity:  inventory.Quantity,
		Reserved:  inventory.Reserved,
		Available: inventory.Quantity - inventory.Reserved,
		Product:   inventory.Product,
	}
}