package main

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	inventoryv1 "github.com/Vladisdev/inventory/pkg/proto/inventory/v1"
	"google.golang.org/protobuf/proto"
)

func TestRequestValidation(t *testing.T) {
	const validUUID = "11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name    string
		request proto.Message
		wantErr bool
	}{
		{
			name:    "GetPart valid UUID",
			request: &inventoryv1.GetPartRequest{Uuid: validUUID},
		},
		{
			name:    "GetPart empty UUID",
			request: &inventoryv1.GetPartRequest{},
			wantErr: true,
		},
		{
			name:    "GetPart malformed UUID",
			request: &inventoryv1.GetPartRequest{Uuid: "abc"},
			wantErr: true,
		},
		{
			name:    "ListParts omitted filter",
			request: &inventoryv1.ListPartsRequest{},
		},
		{
			name:    "ListParts empty filter",
			request: &inventoryv1.ListPartsRequest{Filter: &inventoryv1.PartsFilter{}},
		},
		{
			name: "ListParts empty UUID list",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{}},
			},
		},
		{
			name: "ListParts valid UUIDs",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{validUUID, "22222222-2222-4222-8222-222222222222"}},
			},
		},
		{
			name: "ListParts malformed UUID",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{"abc"}},
			},
			wantErr: true,
		},
		{
			name: "ListParts valid then malformed UUID",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{validUUID, "abc"}},
			},
			wantErr: true,
		},
		{
			name: "ListParts malformed then valid UUID",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{"abc", validUUID}},
			},
			wantErr: true,
		},
		{
			name: "ListParts empty UUID entry",
			request: &inventoryv1.ListPartsRequest{
				Filter: &inventoryv1.PartsFilter{Uuids: []string{""}},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := protovalidate.Validate(tt.request)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v; wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				var validationErr *protovalidate.ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("Validate() error = %T; want a validation error: %v", err, err)
				}
			}
		})
	}
}
