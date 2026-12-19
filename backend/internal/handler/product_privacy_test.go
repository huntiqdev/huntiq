package handlers

import (
	"testing"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

func TestRedactPublicProductRemovesExactLocationAndPrivatePhone(t *testing.T) {
	lat, lng := 9.03, 38.74
	locationHierarchyID := 42
	product := &models.Product{
		Kebele: "Example Kebele", SpecificArea: "House 18",
		Latitude: &lat, Longitude: &lng, SellerPhone: "+251911000000",
		LocationHierarchyID: &locationHierarchyID,
	}

	redactPublicProduct(product, false)

	if product.Kebele != "" || product.SpecificArea != "" || product.LocationHierarchyID != nil || product.Latitude != nil || product.Longitude != nil {
		t.Fatalf("public product retained precise location: %#v", product)
	}
	if product.SellerPhone != "" {
		t.Fatalf("public product retained private phone: %q", product.SellerPhone)
	}
}

func TestRedactPublicProductKeepsOwnerApprovedPublicPhone(t *testing.T) {
	product := &models.Product{SellerPhone: "+251911000000"}
	redactPublicProduct(product, true)
	if product.SellerPhone != "+251911000000" {
		t.Fatalf("explicitly public phone was removed: %q", product.SellerPhone)
	}
}
