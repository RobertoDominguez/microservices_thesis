package inventory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL        string
	internalSecret string
	httpClient     *http.Client
}

func NewClient(baseURL string, internalSecret string) *Client {
	return &Client{
		baseURL:        baseURL,
		internalSecret: internalSecret,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type StockOperationRequest struct {
	Quantity int `json:"quantity"`
}

type InventoryResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	SellerID  uint `json:"seller_id"`
	Quantity  int  `json:"quantity"`
	Reserved  int  `json:"reserved"`
	Available int  `json:"available"`
}

func (c *Client) Reserve(productID uint, quantity int) (*InventoryResponse, error) {
	return c.postStockOperation(fmt.Sprintf("%s/internal/inventory/%d/reserve", c.baseURL, productID), quantity)
}

func (c *Client) Release(productID uint, quantity int) (*InventoryResponse, error) {
	return c.postStockOperation(fmt.Sprintf("%s/internal/inventory/%d/release", c.baseURL, productID), quantity)
}

func (c *Client) Commit(productID uint, quantity int) error {
	_, err := c.postStockOperation(fmt.Sprintf("%s/internal/inventory/%d/commit", c.baseURL, productID), quantity)
	return err
}

func (c *Client) postStockOperation(url string, quantity int) (*InventoryResponse, error) {
	body, err := json.Marshal(StockOperationRequest{
		Quantity: quantity,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", c.internalSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("inventory-service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("inventory-service returned status %d", resp.StatusCode)
	}

	var inventory InventoryResponse
	_ = json.NewDecoder(resp.Body).Decode(&inventory)

	return &inventory, nil
}