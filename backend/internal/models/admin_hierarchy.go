package models

import (
	"time"

	"github.com/google/uuid"
)

// AdminHierarchy represents the hierarchical structure of admins
type AdminHierarchy struct {
	AdminID          uuid.UUID  `json:"admin_id" db:"admin_id"`
	Level            string     `json:"level" db:"level"` // owner, super_admin, head_admin, manager, staff
	ParentID         *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	CreatedBy        uuid.UUID  `json:"created_by" db:"created_by"`
	IsActive         bool       `json:"is_active" db:"is_active"`
	CanCreate        bool       `json:"can_create" db:"can_create"`
	CanSuspend       bool       `json:"can_suspend" db:"can_suspend"`
	SuspendedAt      *time.Time `json:"suspended_at,omitempty" db:"suspended_at"`
	SuspendedBy      *uuid.UUID `json:"suspended_by,omitempty" db:"suspended_by"`
	SuspensionReason *string    `json:"suspension_reason,omitempty" db:"suspension_reason"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

// AdminCreationLog tracks the creation of sub-admins
type AdminCreationLog struct {
	CreatorID  uuid.UUID `json:"creator_id" db:"creator_id"`
	NewAdminID uuid.UUID `json:"new_admin_id" db:"new_admin_id"`
	Level      string    `json:"level" db:"level"`
	Regions    []string  `json:"regions" db:"regions"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AdminRegion represents the regions assigned to an admin
type AdminRegion struct {
	AdminID   uuid.UUID `json:"admin_id" db:"admin_id"`
	Region    string    `json:"region" db:"region"` // addis_ababa, dire_dawa, oromia, amhara, etc.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Ethiopian Regions
const (
	RegionAddisAbaba       = "addis_ababa"
	RegionDireDawa         = "dire_dawa"
	RegionOromia           = "oromia"
	RegionAmhara           = "amhara"
	RegionTigray           = "tigray"
	RegionSNNPR            = "snnpr"
	RegionSomali           = "somali"
	RegionAfar             = "afar"
	RegionBenishangulGumuz = "benishangul_gumuz"
	RegionGambela          = "gambela"
	RegionHarari           = "harari"
	RegionSidama           = "sidama"
)

// Admin Hierarchy Levels
const (
	LevelOwner      = "owner"
	LevelSuperAdmin = "super_admin"
	LevelHeadAdmin  = "head_admin"
	LevelManager    = "manager"
	LevelStaff      = "staff"
)

// ValidRegions is the list of all valid Ethiopian regions
var ValidRegions = []string{
	RegionAddisAbaba,
	RegionDireDawa,
	RegionOromia,
	RegionAmhara,
	RegionTigray,
	RegionSNNPR,
	RegionSomali,
	RegionAfar,
	RegionBenishangulGumuz,
	RegionGambela,
	RegionHarari,
	RegionSidama,
}

// RegionNames maps region codes to human-readable names
var RegionNames = map[string]string{
	RegionAddisAbaba:       "Addis Ababa",
	RegionDireDawa:         "Dire Dawa",
	RegionOromia:           "Oromia",
	RegionAmhara:           "Amhara",
	RegionTigray:           "Tigray",
	RegionSNNPR:            "Southern Nations, Nationalities, and Peoples' Region",
	RegionSomali:           "Somali",
	RegionAfar:             "Afar",
	RegionBenishangulGumuz: "Benishangul-Gumuz",
	RegionGambela:          "Gambela",
	RegionHarari:           "Harari",
	RegionSidama:           "Sidama",
}
