package main

import (
	"cmp"
	"context"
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
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultGRPCAddr = ":50051"
	shutdownTimeout = 10 * time.Second
)

var ErrPartNotFound = status.Error(codes.NotFound, "part not found")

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

	res := make([]*inventoryv1.Part, 0, len(s.store))

	filter := req.GetFilter()
	for _, p := range s.store {
		if matchesFilter(p, filter) {
			res = append(res, proto.CloneOf(p))
		}
	}

	slices.SortFunc(res, func(a, b *inventoryv1.Part) int {
		return cmp.Compare(a.GetUuid(), b.GetUuid())
	})

	return &inventoryv1.ListPartsResponse{Parts: res}, nil
}

func matchesFilter(p *inventoryv1.Part, f *inventoryv1.PartsFilter) bool {
	return matchesAny(f.GetUuids(), p.GetUuid()) &&
		matchesAny(f.GetNames(), p.GetName()) &&
		matchesAny(f.GetCategories(), p.GetCategory()) &&
		matchesAny(f.GetManufacturerCountries(), p.GetManufacturer().GetCountry()) &&
		(len(f.GetTags()) == 0 || slices.ContainsFunc(f.GetTags(), func(t string) bool {
			return slices.Contains(p.GetTags(), t)
		}))
}

func matchesAny[T comparable](list []T, v T) bool {
	return len(list) == 0 || slices.Contains(list, v)
}

func main() {
	addr := envOr("INVENTORY_GRPC_ADDR", defaultGRPCAddr)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.GRPCLoggerInterceptor(),
			interceptor.GRPCValidateInterceptor(),
		),
	)
	createdAt := timestamppb.New(time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC))
	updatedAt := timestamppb.New(time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC))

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
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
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
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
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
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
	}

	inventoryv1.RegisterInventoryServiceServer(s, service)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(s, healthServer)
	reflection.Register(s)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.Serve(lis)
	}()

	log.Printf("gRPC server listening at %v", lis.Addr())

	notifyCtx, notifyCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer notifyCancel()

	select {
	case <-notifyCtx.Done():
		log.Println("Shutting down server...")
		healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
		gracefulStop(s)
	case err := <-serveErr:
		if err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
		return
	}

	if err := <-serveErr; err != nil {
		log.Printf("serve: %v", err)
	}

	log.Println("Server gracefully stopped")
}

func gracefulStop(s *grpc.Server) {
	done := make(chan struct{})
	go func() {
		s.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(shutdownTimeout):
		log.Println("graceful shutdown timed out, forcing stop")
		s.Stop()
		<-done
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
