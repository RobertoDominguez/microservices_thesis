package inventory

import (
	"context"

	inventorypb "inventory-service/internal/pb"
)

type GRPCServer struct {
	inventorypb.UnimplementedInventoryServiceServer
	service *Service
}

func NewGRPCServer(service *Service) *GRPCServer {
	return &GRPCServer{
		service: service,
	}
}

func (s *GRPCServer) ReserveStock(ctx context.Context, req *inventorypb.StockRequest) (*inventorypb.InventoryResponse, error) {
	result, err := s.service.Reserve(uint(req.ProductId), StockOperationInput{
		Quantity: int(req.Quantity),
	})
	if err != nil {
		return nil, err
	}

	return toProto(result), nil
}

func (s *GRPCServer) ReleaseStock(ctx context.Context, req *inventorypb.StockRequest) (*inventorypb.InventoryResponse, error) {
	result, err := s.service.Release(uint(req.ProductId), StockOperationInput{
		Quantity: int(req.Quantity),
	})
	if err != nil {
		return nil, err
	}

	return toProto(result), nil
}

func (s *GRPCServer) CommitStock(ctx context.Context, req *inventorypb.StockRequest) (*inventorypb.OperationResponse, error) {
	err := s.service.Commit(uint(req.ProductId), StockOperationInput{
		Quantity: int(req.Quantity),
	})
	if err != nil {
		return &inventorypb.OperationResponse{
			Success: false,
			Message: err.Error(),
		}, err
	}

	return &inventorypb.OperationResponse{
		Success: true,
		Message: "stock committed successfully",
	}, nil
}

func (s *GRPCServer) GetInventory(ctx context.Context, req *inventorypb.ProductRequest) (*inventorypb.InventoryResponse, error) {
	result, err := s.service.GetByProductID(uint(req.ProductId))
	if err != nil {
		return nil, err
	}

	return toProto(result), nil
}

func toProto(item *InventoryResponse) *inventorypb.InventoryResponse {
	return &inventorypb.InventoryResponse{
		Id:        uint64(item.ID),
		ProductId: uint64(item.ProductID),
		SellerId:  uint64(item.SellerID),
		Quantity:  int32(item.Quantity),
		Reserved:  int32(item.Reserved),
		Available: int32(item.Available),
	}
}