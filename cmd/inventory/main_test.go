package main

import (
	"slices"
	"testing"

	inventoryv1 "github.com/Vladisdev/inventory/pkg/proto/inventory/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type filters struct {
	uuids                 []string
	names                 []string
	categories            []inventoryv1.Category
	manufacturerCountries []string
	tags                  []string
}

func TestInventoryService_GetPart(t *testing.T) {
	tc := []struct {
		name       string
		uuid       string
		wantPart   *inventoryv1.Part
		wantErr    bool
		emptyStore bool
	}{
		{
			name: "correct uuid",
			uuid: "11111111-1111-4111-8111-111111111111",
			wantPart: &inventoryv1.Part{
				Uuid:         "11111111-1111-4111-8111-111111111111",
				Name:         "Orbital engine",
				Category:     inventoryv1.Category_CATEGORY_ENGINE,
				Manufacturer: &inventoryv1.Manufacturer{Country: "Germany"},
				Tags:         []string{"engine", "orbital", "propulsion"},
			},
			wantErr: false,
		},
		{
			name:    "incorrect uuid",
			uuid:    "11111111-1111-4111-8111-234511111111",
			wantErr: true,
		},
		{
			name:    "empty uuid",
			wantErr: true,
		},
		{
			name:       "empty store",
			uuid:       "11111111-1111-4111-8111-111111111111",
			wantErr:    true,
			emptyStore: true,
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			svc := &inventoryService{
				store: map[string]*inventoryv1.Part{
					"11111111-1111-4111-8111-111111111111": {
						Uuid:         "11111111-1111-4111-8111-111111111111",
						Name:         "Orbital engine",
						Category:     inventoryv1.Category_CATEGORY_ENGINE,
						Manufacturer: &inventoryv1.Manufacturer{Country: "Germany"},
						Tags:         []string{"engine", "orbital", "propulsion"},
					},
				},
			}

			if tt.emptyStore {
				svc.store = nil
			}
			req := &inventoryv1.GetPartRequest{
				Uuid: tt.uuid,
			}
			resp, err := svc.GetPart(t.Context(), req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetPart() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				if status.Code(err) != codes.NotFound {
					t.Fatalf("GetPart() failed: %v", err)
				}
				if resp != nil {
					t.Fatalf("GetPart() response = %v; want nil on error", resp)
				}

				return
			}

			if !proto.Equal(resp.GetPart(), tt.wantPart) {
				t.Fatalf("GetPart() part = %v; want %v", resp.GetPart(), tt.wantPart)
			}
		})
	}
}

func TestInventoryService_ListParts(t *testing.T) {
	tc := []struct {
		name       string
		filters    filters
		omitFilter bool
		wantUUIDs  []string
		emptyStore bool
	}{
		{
			name:      "no filters",
			filters:   filters{},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"},
		},
		{
			name:       "nil filters",
			omitFilter: true,
			wantUUIDs:  []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"},
		},
		{
			name: "filter categories",
			filters: filters{
				categories: []inventoryv1.Category{
					inventoryv1.Category_CATEGORY_FUEL,
					inventoryv1.Category_CATEGORY_ENGINE,
				},
			},
			wantUUIDs: []string{"22222222-2222-4222-8222-222222222222", "11111111-1111-4111-8111-111111111111"},
		},
		{
			name: "filter categories + country",
			filters: filters{
				categories: []inventoryv1.Category{
					inventoryv1.Category_CATEGORY_FUEL,
					inventoryv1.Category_CATEGORY_ENGINE,
				},
				manufacturerCountries: []string{"Germany"},
			},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111"},
		},
		{
			name: "unknown UUID",
			filters: filters{
				uuids: []string{"11111111-1111-4111-8111-111111112341"},
			},
			wantUUIDs: nil,
		},
		{
			name: "tags",
			filters: filters{
				tags: []string{"engine", "storage"},
			},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"},
		},
		{
			name: "name",
			filters: filters{
				names: []string{"Orbital engine", "Fuel tank"},
			},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"},
		},
		{
			name: "name + country (conflict)",
			filters: filters{
				names:                 []string{"Orbital engine"},
				manufacturerCountries: []string{"USA"},
			},
			wantUUIDs: nil,
		},
		{
			name: "UUIDs use OR",
			filters: filters{uuids: []string{
				"11111111-1111-4111-8111-111111111111",
				"22222222-2222-4222-8222-222222222222",
			}},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"},
		},
		{
			name: "known and unknown UUIDs",
			filters: filters{uuids: []string{
				"11111111-1111-4111-8111-111111111111",
				"11111111-1111-4111-8111-111111112341",
			}},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111"},
		},
		{
			name:      "countries use OR",
			filters:   filters{manufacturerCountries: []string{"Germany", "USA"}},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"},
		},
		{
			name:    "unknown name",
			filters: filters{names: []string{"Missing part"}},
		},
		{
			name:    "unstocked category",
			filters: filters{categories: []inventoryv1.Category{inventoryv1.Category_CATEGORY_WING}},
		},
		{
			name:    "unknown country",
			filters: filters{manufacturerCountries: []string{"France"}},
		},
		{
			name:    "unknown tag",
			filters: filters{tags: []string{"missing"}},
		},
		{
			name:      "known and unknown tags",
			filters:   filters{tags: []string{"missing", "engine"}},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111"},
		},
		{
			name:      "multiple matching tags do not duplicate parts",
			filters:   filters{tags: []string{"engine", "orbital", "engine"}},
			wantUUIDs: []string{"11111111-1111-4111-8111-111111111111"},
		},
		{
			name: "duplicate UUIDs do not duplicate parts",
			filters: filters{uuids: []string{
				"22222222-2222-4222-8222-222222222222",
				"22222222-2222-4222-8222-222222222222",
			}},
			wantUUIDs: []string{"22222222-2222-4222-8222-222222222222"},
		},
		{
			name: "all fields use AND",
			filters: filters{
				uuids:                 []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"},
				names:                 []string{"Orbital engine", "Fuel tank"},
				categories:            []inventoryv1.Category{inventoryv1.Category_CATEGORY_ENGINE, inventoryv1.Category_CATEGORY_FUEL},
				manufacturerCountries: []string{"Germany", "USA"},
				tags:                  []string{"storage"},
			},
			wantUUIDs: []string{"22222222-2222-4222-8222-222222222222"},
		},
		{
			name: "UUID and category conflict",
			filters: filters{
				uuids:      []string{"11111111-1111-4111-8111-111111111111"},
				categories: []inventoryv1.Category{inventoryv1.Category_CATEGORY_FUEL},
			},
		},
		{
			name: "tags and country conflict",
			filters: filters{
				tags:                  []string{"engine"},
				manufacturerCountries: []string{"USA"},
			},
		},
		{
			name:       "empty store without filter",
			emptyStore: true,
			omitFilter: true,
		},
		{
			name:       "empty store with filter",
			emptyStore: true,
			filters:    filters{tags: []string{"engine"}},
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			svc := &inventoryService{
				store: map[string]*inventoryv1.Part{
					"11111111-1111-4111-8111-111111111111": {
						Uuid:         "11111111-1111-4111-8111-111111111111",
						Name:         "Orbital engine",
						Category:     inventoryv1.Category_CATEGORY_ENGINE,
						Manufacturer: &inventoryv1.Manufacturer{Country: "Germany"},
						Tags:         []string{"engine", "orbital", "propulsion"},
					},
					"22222222-2222-4222-8222-222222222222": {
						Uuid:         "22222222-2222-4222-8222-222222222222",
						Name:         "Fuel tank",
						Category:     inventoryv1.Category_CATEGORY_FUEL,
						Manufacturer: &inventoryv1.Manufacturer{Country: "USA"},
						Tags:         []string{"fuel", "tank", "storage"},
					},
					"33333333-3333-4333-8333-333333333333": {
						Uuid:         "33333333-3333-4333-8333-333333333333",
						Name:         "Observation porthole",
						Category:     inventoryv1.Category_CATEGORY_PORTHOLE,
						Manufacturer: &inventoryv1.Manufacturer{Country: "Japan"},
						Tags:         []string{"porthole", "glass", "observation"},
					},
				},
			}
			if tt.emptyStore {
				svc.store = nil
			}
			wantParts := make(map[string]*inventoryv1.Part, len(svc.store))
			for uuid, part := range svc.store {
				wantParts[uuid] = proto.Clone(part).(*inventoryv1.Part)
			}
			req := &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{
					Categories:            tt.filters.categories,
					Uuids:                 tt.filters.uuids,
					ManufacturerCountries: tt.filters.manufacturerCountries,
					Tags:                  tt.filters.tags,
					Names:                 tt.filters.names,
				},
			}
			if tt.omitFilter {
				req.Filter = nil
			}
			resp, err := svc.ListParts(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if resp == nil {
				t.Fatal("ListParts() returned a nil response")
			}

			if len(resp.Parts) != len(tt.wantUUIDs) {
				t.Fatalf("len(resp.Parts)=%d; want %d", len(resp.Parts), len(tt.wantUUIDs))
			}

			respUUIDs := make([]string, 0, len(resp.Parts))
			wantUUIDs := slices.Clone(tt.wantUUIDs)
			for _, part := range resp.Parts {
				if part == nil {
					t.Fatal("ListParts() returned a nil part")
				}
				if !proto.Equal(part, wantParts[part.Uuid]) {
					t.Errorf("ListParts() part = %v; want %v", part, wantParts[part.Uuid])
				}
				respUUIDs = append(respUUIDs, part.Uuid)
			}

			slices.Sort(respUUIDs)
			slices.Sort(wantUUIDs)

			if !slices.Equal(respUUIDs, wantUUIDs) {
				t.Fatalf("respUUIDs=%v; want %v", respUUIDs, wantUUIDs)
			}
		})
	}
}

func TestInventoryService_ListPartsSortedAndCloned(t *testing.T) {
	svc := &inventoryService{
		store: map[string]*inventoryv1.Part{
			"33333333-3333-4333-8333-333333333333": {Uuid: "33333333-3333-4333-8333-333333333333", Name: "third"},
			"11111111-1111-4111-8111-111111111111": {Uuid: "11111111-1111-4111-8111-111111111111", Name: "first"},
			"22222222-2222-4222-8222-222222222222": {Uuid: "22222222-2222-4222-8222-222222222222", Name: "second"},
		},
	}

	resp, err := svc.ListParts(t.Context(), &inventoryv1.ListPartsRequest{})
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, 0, len(resp.Parts))
	for _, part := range resp.Parts {
		got = append(got, part.GetUuid())
	}

	want := []string{
		"11111111-1111-4111-8111-111111111111",
		"22222222-2222-4222-8222-222222222222",
		"33333333-3333-4333-8333-333333333333",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ListParts() UUIDs = %v; want %v", got, want)
	}

	resp.Parts[0].Name = "mutated"
	if svc.store[want[0]].GetName() == "mutated" {
		t.Fatal("ListParts() returned a part that aliases the store")
	}
}
