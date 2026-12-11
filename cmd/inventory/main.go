package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/Vladisdev/inventory/internal/interceptor"
	inventoryv1 "github.com/Vladisdev/inventory/pkg/proto/inventory/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const port = 50051

var ErrPartNotFound = status.Error(codes.NotFound, "Item not found")

type inventoryService struct {
	inventoryv1.UnimplementedInventoryServiceServer

	mu    sync.RWMutex
	store map[string]*inventoryv1.Part
}

func (s *inventoryService) GetPart(_ context.Context, req *inventoryv1.GetPartRequest) (*inventoryv1.GetPartResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.store[req.Uuid]
	if !ok {
		return nil, ErrPartNotFound
	}

	return &inventoryv1.GetPartResponse{
		Part: proto.CloneOf(p),
	}, nil
}

func (s *inventoryService) ListParts(_ context.Context, req *inventoryv1.ListPartsRequest) (*inventoryv1.ListPartsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var res []*inventoryv1.Part

	uuids := req.GetFilter().GetUuids()
	names := req.GetFilter().GetNames()
	categories := req.GetFilter().GetCategories()
	countries := req.GetFilter().GetManufacturerCountries()
	tags := req.GetFilter().GetTags()
	for _, p := range s.store {
		if len(uuids) > 0 && !slices.Contains(uuids, p.GetUuid()) {
			continue
		}

		if len(names) > 0 && !slices.Contains(names, p.GetName()) {
			continue
		}

		if len(categories) > 0 && !slices.Contains(categories, p.GetCategory()) {
			continue
		}

		if len(countries) > 0 && !slices.Contains(countries, p.GetManufacturer().GetCountry()) {
			continue
		}

		matchedTags := len(tags) == 0
		for _, tag := range tags {
			if slices.Contains(p.Tags, tag) {
				matchedTags = true
			}
		}

		if !matchedTags {
			continue
		}

		res = append(res, proto.CloneOf(p))
	}
	return &inventoryv1.ListPartsResponse{Parts: res}, nil
}

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
		return
	}
	defer func() {
		if err := lis.Close(); err != nil {
			log.Printf("failed to close listener: %v", err)
		}
	}()

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Logger(),
			interceptor.GRPCValidateInterceptor(),
		),
	)
	service := &inventoryService{
		store: map[string]*inventoryv1.Part{
			"11111111-1111-4111-8111-111111111111": {
				Uuid:          "11111111-1111-4111-8111-111111111111",
				Name:          "Orbital engine",
				Description:   "Compact engine for orbital maneuvering",
				Price:         125000,
				StockQuantity: 8,
				Category:      inventoryv1.Category_CATEGORY_ENGINE,
				Dimensions:    &inventoryv1.Dimensions{Length: 180, Width: 90, Height: 95, Weight: 420},
				Manufacturer:  &inventoryv1.Manufacturer{Name: "Orbital Works", Country: "Germany", Website: "https://orbital-works.example"},
				Tags:          []string{"engine", "orbital", "propulsion"},
				Metadata: map[string]*inventoryv1.Value{
					"thrust_kn": {Value: &inventoryv1.Value_DoubleValue{DoubleValue: 45.5}},
				},
				CreatedAt: timestamppb.New(time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)),
				UpdatedAt: timestamppb.New(time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)),
			},
			"22222222-2222-4222-8222-222222222222": {
				Uuid:          "22222222-2222-4222-8222-222222222222",
				Name:          "Fuel tank",
				Description:   "Reinforced tank for liquid propellant",
				Price:         18500,
				StockQuantity: 24,
				Category:      inventoryv1.Category_CATEGORY_FUEL,
				Dimensions:    &inventoryv1.Dimensions{Length: 220, Width: 120, Height: 120, Weight: 160},
				Manufacturer:  &inventoryv1.Manufacturer{Name: "Atlas Fuel Systems", Country: "USA", Website: "https://atlas-fuel.example"},
				Tags:          []string{"fuel", "tank", "storage"},
				Metadata: map[string]*inventoryv1.Value{
					"capacity_liters": {Value: &inventoryv1.Value_Int64Value{Int64Value: 2000}},
					"certified":       {Value: &inventoryv1.Value_BoolValue{BoolValue: true}},
				},
				CreatedAt: timestamppb.New(time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)),
				UpdatedAt: timestamppb.New(time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)),
			},
			"33333333-3333-4333-8333-333333333333": {
				Uuid:          "33333333-3333-4333-8333-333333333333",
				Name:          "Observation porthole",
				Description:   "Pressure-resistant porthole with protective coating",
				Price:         4200,
				StockQuantity: 36,
				Category:      inventoryv1.Category_CATEGORY_PORTHOLE,
				Dimensions:    &inventoryv1.Dimensions{Length: 65, Width: 65, Height: 12, Weight: 28},
				Manufacturer:  &inventoryv1.Manufacturer{Name: "ClearSpace Glass", Country: "Japan", Website: "https://clearspace-glass.example"},
				Tags:          []string{"porthole", "glass", "observation"},
				Metadata: map[string]*inventoryv1.Value{
					"material": {Value: &inventoryv1.Value_StringValue{StringValue: "quartz"}},
				},
				CreatedAt: timestamppb.New(time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)),
				UpdatedAt: timestamppb.New(time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)),
			},
		},
	}

	inventoryv1.RegisterInventoryServiceServer(s, service)
	reflection.Register(s)

	go func() {
		log.Printf("gRPC server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	log.Println("Shutting down server...")
	s.GracefulStop()
	log.Println("Server gracefully stopped")
}
