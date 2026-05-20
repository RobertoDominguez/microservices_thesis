package inventory

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not list inventory",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *Handler) ListMyInventory(c *gin.Context) {
	sellerID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}

	items, err := h.service.ListBySeller(sellerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not list seller inventory",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetByProductID(c *gin.Context) {
	productID, err := parseID(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid product id",
		})
		return
	}

	item, err := h.service.GetByProductID(productID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "inventory not found",
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) UpdateQuantity(c *gin.Context) {
	sellerID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}

	productID, err := parseID(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid product id",
		})
		return
	}

	var input UpdateInventoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})
		return
	}

	item, err := h.service.UpdateQuantity(sellerID, productID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) Reserve(c *gin.Context) {
	sellerID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}

	productID, err := parseID(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid product id",
		})
		return
	}

	var input StockOperationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})
		return
	}

	item, err := h.service.ReserveBySeller(sellerID, productID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) Release(c *gin.Context) {
	sellerID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}

	productID, err := parseID(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid product id",
		})
		return
	}

	var input StockOperationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})
		return
	}

	item, err := h.service.ReleaseBySeller(sellerID, productID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func getUserID(c *gin.Context) (uint, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		return 0, false
	}

	return userID, true
}

func parseID(value string) (uint, error) {
	parsedID, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(parsedID), nil
}