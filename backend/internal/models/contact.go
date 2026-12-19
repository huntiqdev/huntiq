package models

import "time"

type ContactPreferences struct {
	PhoneVisibility              string    `json:"phone_visibility"`
	PhoneRequestRequiresVerified bool      `json:"phone_request_requires_verified"`
	UpdatedAt                    time.Time `json:"updated_at,omitempty"`
}

type ContactRequest struct {
	ID                   int64     `json:"id"`
	OwnerID              int       `json:"owner_id,omitempty"`
	RequesterID          int       `json:"requester_id,omitempty"`
	RequesterDisplayName string    `json:"requester_display_name,omitempty"`
	ProductID            *int      `json:"product_id,omitempty"`
	ProductTitle         string    `json:"product_title,omitempty"`
	Status               string    `json:"status"`
	CreatedAt            time.Time `json:"created_at"`
	ExpiresAt            time.Time `json:"expires_at"`
}
