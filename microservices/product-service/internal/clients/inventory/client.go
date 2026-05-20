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

type CreateInventoryRequest struct {
	ProductID uint `json:"product_id"`
	SellerID  uint `json:"seller_id"`
	Quantity  int  `json:"quantity"`
}

func (c *Client) CreateInventory(input CreateInventoryRequest) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/internal/inventory", c.baseURL)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", c.internalSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("inventory-service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("inventory-service returned status %d", resp.StatusCode)
	}

	return nil
}