package main

import (
	"errors"
	"testing"
)

func TestParseMessage(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantAction  string
		wantKeyword string
		wantErr     error
	}{
		{name: "Valid harga", input: "harga kertas a4", wantAction: "harga", wantKeyword: "kertas a4", wantErr: nil},
		{name: "Valid stock uppercase", input: "  STOCK   Pulpen Hitam ", wantAction: "stock", wantKeyword: "pulpen hitam", wantErr: nil},
		{name: "Valid tagihan", input: "tagihan toko jaya", wantAction: "tagihan", wantKeyword: "toko jaya", wantErr: nil},
		{name: "Missing item name", input: "harga", wantErr: ErrMissingKeyword},
		{name: "Unknown command", input: "halo admin", wantErr: ErrUnknownCommand},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseMessage(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if got.Action != tc.wantAction || got.Keyword != tc.wantKeyword {
				t.Errorf("got %+v, want {Action:%s Keyword:%s}", got, tc.wantAction, tc.wantKeyword)
			}
		})
	}
}
