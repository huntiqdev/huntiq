package handlers

import "github.com/your-org/used-tools-marketplace/internal/models"

func redactPublicProduct(product *models.Product, phoneAllowed bool) {
	if product == nil {
		return
	}
	product.Kebele = ""
	product.SpecificArea = ""
	product.LocationHierarchyID = nil
	product.Latitude = nil
	product.Longitude = nil
	if !phoneAllowed {
		product.SellerPhone = ""
	}
}
