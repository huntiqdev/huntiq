package service

import (
	"math"
	"testing"
)

func TestValidateProviderPayment(t *testing.T) {
	tests := []struct {
		name           string
		expectedAmount float64
		expectedUnit   string
		receivedAmount float64
		receivedUnit   string
		providerRef    string
		wantErr        bool
	}{
		{name: "exact payment", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 12.34, receivedUnit: "etb", providerRef: "TB-100"},
		{name: "missing provider reference", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 12.34, receivedUnit: "ETB", wantErr: true},
		{name: "underpayment", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 12.33, receivedUnit: "ETB", providerRef: "TB-101", wantErr: true},
		{name: "overpayment", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 12.35, receivedUnit: "ETB", providerRef: "TB-102", wantErr: true},
		{name: "zero payment", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 0, receivedUnit: "ETB", providerRef: "TB-103", wantErr: true},
		{name: "currency mismatch", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: 12.34, receivedUnit: "USD", providerRef: "TB-104", wantErr: true},
		{name: "non-finite amount", expectedAmount: 12.34, expectedUnit: "ETB", receivedAmount: math.NaN(), receivedUnit: "ETB", providerRef: "TB-105", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProviderPayment(tt.expectedAmount, tt.expectedUnit, tt.receivedAmount, tt.receivedUnit, tt.providerRef)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProviderPayment() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
