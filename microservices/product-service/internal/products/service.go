package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"product-service/internal/cache"
	inventoryclient "product-service/internal/clients/inventory"
	"product-service/internal/models"
	"product-service/internal/search"

	"gorm.io/gorm"
)

type Service struct {
	db              *gorm.DB
	inventoryClient *inventoryclient.Client
	cache           *cache.RedisCache
	search          *search.ElasticsearchClient
}

func NewService(
	db *gorm.DB,
	inventoryClient *inventoryclient.Client,
	cache *cache.RedisCache,
	search *search.ElasticsearchClient,
) *Service {
	return &Service{
		db:              db,
		inventoryClient: inventoryClient,
		cache:           cache,
		search:          search,
	}
}

type ProductInput struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Category    string  `json:"category"`
	Quantity    int     `json:"quantity" binding:"gte=0"`
}

func (s *Service) List(searchQuery string) ([]models.Product, error) {
	ctx := context.Background()

	if searchQuery != "" && s.search != nil {
		products, err := s.search.SearchProducts(ctx, searchQuery)
		if err == nil {
			return products, nil
		}
	}

	cacheKey := "products:list:all"

	if searchQuery == "" && s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
			var products []models.Product
			if err := json.Unmarshal([]byte(cached), &products); err == nil {
				return products, nil
			}
		}
	}

	var products []models.Product

	query := s.db.Model(&models.Product{})

	if searchQuery != "" {
		like := "%" + searchQuery + "%"
		query = query.Where("name ILIKE ? OR category ILIKE ? OR description ILIKE ?", like, like, like)
	}

	if err := query.Order("id DESC").Find(&products).Error; err != nil {
		return nil, err
	}

	if searchQuery == "" && s.cache != nil {
		if body, err := json.Marshal(products); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(body), 30*time.Second)
		}
	}

	return products, nil
}

func (s *Service) ListBySeller(sellerID uint, searchQuery string) ([]models.Product, error) {
	var products []models.Product

	query := s.db.Model(&models.Product{}).Where("seller_id = ?", sellerID)

	if searchQuery != "" {
		like := "%" + searchQuery + "%"
		query = query.Where("(name ILIKE ? OR category ILIKE ? OR description ILIKE ?)", like, like, like)
	}

	if err := query.Order("id DESC").Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (s *Service) GetByID(id uint) (*models.Product, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("products:id:%d", id)

	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
			var product models.Product
			if err := json.Unmarshal([]byte(cached), &product); err == nil {
				return &product, nil
			}
		}
	}

	var product models.Product

	if err := s.db.First(&product, id).Error; err != nil {
		return nil, err
	}

	if s.cache != nil {
		if body, err := json.Marshal(product); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(body), 1*time.Minute)
		}
	}

	return &product, nil
}

func (s *Service) Create(sellerID uint, input ProductInput) (*models.Product, error) {
	ctx := context.Background()

	product := models.Product{
		SellerID:    sellerID,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Category:    input.Category,
	}

	if err := s.db.Create(&product).Error; err != nil {
		return nil, err
	}

	err := s.inventoryClient.CreateInventory(inventoryclient.CreateInventoryRequest{
		ProductID: product.ID,
		SellerID:  sellerID,
		Quantity:  input.Quantity,
	})

	if err != nil {
		_ = s.db.Delete(&product).Error
		return nil, err
	}

	if s.search != nil {
		_ = s.search.IndexProduct(ctx, product)
	}

	s.clearProductCache(ctx, product.ID)

	return &product, nil
}

func (s *Service) Update(sellerID uint, id uint, input ProductInput) (*models.Product, error) {
	ctx := context.Background()

	var product models.Product

	if err := s.db.Where("id = ? AND seller_id = ?", id, sellerID).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found or does not belong to seller")
		}

		return nil, err
	}

	product.Name = input.Name
	product.Description = input.Description
	product.Price = input.Price
	product.Category = input.Category

	if err := s.db.Save(&product).Error; err != nil {
		return nil, err
	}

	err := s.inventoryClient.CreateInventory(inventoryclient.CreateInventoryRequest{
		ProductID: product.ID,
		SellerID:  sellerID,
		Quantity:  input.Quantity,
	})

	if err != nil {
		return nil, err
	}

	if s.search != nil {
		_ = s.search.IndexProduct(ctx, product)
	}

	s.clearProductCache(ctx, product.ID)

	return &product, nil
}

func (s *Service) Delete(sellerID uint, id uint) error {
	ctx := context.Background()

	var product models.Product

	if err := s.db.Where("id = ? AND seller_id = ?", id, sellerID).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found or does not belong to seller")
		}

		return err
	}

	if err := s.db.Delete(&product).Error; err != nil {
		return err
	}

	if s.search != nil {
		_ = s.search.DeleteProduct(ctx, product.ID)
	}

	s.clearProductCache(ctx, product.ID)

	return nil
}

func (s *Service) clearProductCache(ctx context.Context, productID uint) {
	if s.cache == nil {
		return
	}

	_ = s.cache.Delete(
		ctx,
		"products:list:all",
		fmt.Sprintf("products:id:%d", productID),
	)
}