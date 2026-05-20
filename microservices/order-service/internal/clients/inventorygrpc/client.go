package inventorygrpc

import (
	"context"
	"time"

	inventorypb "order-service/internal/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client inventorypb.InventoryServiceClient
}

type InventoryResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	SellerID  uint `json:"seller_id"`
	Quantity  int  `json:"quantity"`
	Reserved  int  `json:"reserved"`
	Available int  `json:"available"`
}

func NewClient(address string) (*Client, error) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:   conn,
		client: inventorypb.NewInventoryServiceClient(conn),
	}, nil
}

func (c *Client) Reserve(productID uint, quantity int) (*InventoryResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := c.client.ReserveStock(ctx, &inventorypb.StockRequest{
		ProductId: uint64(productID),
		Quantity:  int32(quantity),
	})
	if err != nil {
		return nil, err
	}

	return fromProto(res), nil
}

func (c *Client) Release(productID uint, quantity int) (*InventoryResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := c.client.ReleaseStock(ctx, &inventorypb.StockRequest{
		ProductId: uint64(productID),
		Quantity:  int32(quantity),
	})
	if err != nil {
		return nil, err
	}

	return fromProto(res), nil
}

func (c *Client) Commit(productID uint, quantity int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.client.CommitStock(ctx, &inventorypb.StockRequest{
		ProductId: uint64(productID),
		Quantity:  int32(quantity),
	})

	return err
}

func (c *Client) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func fromProto(item *inventorypb.InventoryResponse) *InventoryResponse {
	return &InventoryResponse{
		ID:        uint(item.Id),
		ProductID: uint(item.ProductId),
		SellerID:  uint(item.SellerId),
		Quantity:  int(item.Quantity),
		Reserved:  int(item.Reserved),
		Available: int(item.Available),
	}
}