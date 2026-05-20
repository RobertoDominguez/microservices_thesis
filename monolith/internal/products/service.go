package products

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

type ProductInput struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Category    string  `json:"category"`
	Quantity    int     `json:"quantity" binding:"gte=0"`
}

func (s *Service) List(search string) ([]models.Product, error) {
	var products []models.Product

	query := s.db.Model(&models.Product{}).Preload("Seller")

	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR category ILIKE ?", like, like)
	}

	if err := query.Order("id DESC").Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (s *Service) ListBySeller(sellerID uint, search string) ([]models.Product, error) {
	var products []models.Product

	query := s.db.Model(&models.Product{}).
		Preload("Seller").
		Where("seller_id = ?", sellerID)

	if search != "" {
		like := "%" + search + "%"
		query = query.Where("(name ILIKE ? OR category ILIKE ?)", like, like)
	}

	if err := query.Order("id DESC").Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (s *Service) GetByID(id uint) (*models.Product, error) {
	var product models.Product

	if err := s.db.Preload("Seller").First(&product, id).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (s *Service) Create(sellerID uint, input ProductInput) (*models.Product, error) {
	var product models.Product

	err := s.db.Transaction(func(tx *gorm.DB) error {
		product = models.Product{
			SellerID:    sellerID,
			Name:        input.Name,
			Description: input.Description,
			Price:       input.Price,
			Category:    input.Category,
		}

		if err := tx.Create(&product).Error; err != nil {
			return err
		}

		inventory := models.Inventory{
			ProductID: product.ID,
			Quantity:  input.Quantity,
			Reserved:  0,
		}

		if err := tx.Create(&inventory).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Seller").First(&product, product.ID).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (s *Service) Update(sellerID uint, id uint, input ProductInput) (*models.Product, error) {
	var product models.Product

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND seller_id = ?", id, sellerID).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("product not found or does not belong to seller")
			}

			return err
		}

		product.Name = input.Name
		product.Description = input.Description
		product.Price = input.Price
		product.Category = input.Category

		if err := tx.Save(&product).Error; err != nil {
			return err
		}

		var inventory models.Inventory
		if err := tx.Where("product_id = ?", product.ID).First(&inventory).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				inventory = models.Inventory{
					ProductID: product.ID,
					Quantity:  input.Quantity,
					Reserved:  0,
				}
				return tx.Create(&inventory).Error
			}

			return err
		}

		if input.Quantity < inventory.Reserved {
			return errors.New("quantity cannot be lower than reserved stock")
		}

		inventory.Quantity = input.Quantity

		if err := tx.Save(&inventory).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Seller").First(&product, product.ID).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (s *Service) Delete(sellerID uint, id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var product models.Product

		if err := tx.Where("id = ? AND seller_id = ?", id, sellerID).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("product not found or does not belong to seller")
			}

			return err
		}

		if err := tx.Where("product_id = ?", product.ID).Delete(&models.Inventory{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&product).Error; err != nil {
			return err
		}

		return nil
	})
}