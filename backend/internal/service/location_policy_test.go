package service

import (
	"math"
	"testing"
)

func floatPtr(value float64) *float64 { return &value }

func TestValidateCoordinatePair(t *testing.T) {
	tests := []struct {
		name      string
		lat       *float64
		lng       *float64
		wantError bool
	}{
		{name: "coordinates optional"},
		{name: "valid Ethiopia coordinate", lat: floatPtr(9.03), lng: floatPtr(38.74)},
		{name: "valid boundary", lat: floatPtr(-90), lng: floatPtr(180)},
		{name: "latitude only", lat: floatPtr(9), wantError: true},
		{name: "longitude only", lng: floatPtr(38), wantError: true},
		{name: "latitude below range", lat: floatPtr(-90.1), lng: floatPtr(38), wantError: true},
		{name: "longitude above range", lat: floatPtr(9), lng: floatPtr(180.1), wantError: true},
		{name: "nan latitude", lat: floatPtr(math.NaN()), lng: floatPtr(38), wantError: true},
		{name: "infinite longitude", lat: floatPtr(9), lng: floatPtr(math.Inf(1)), wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCoordinatePair(tt.lat, tt.lng)
			if (err != nil) != tt.wantError {
				t.Fatalf("validateCoordinatePair() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}
