package models

// CategoryIDs holds the authoritative category ID constants used by the
// classification engine and announcement classifier.
//
// Design rule: these are the ONLY place integer category IDs appear in Go code.
// If a category is renumbered (rare, but possible), update it here and the
// change propagates to every consumer automatically.
//
// IDs here map to category_hierarchy rows with classification_system_code values:
//   SYS_EMP  — workforce / employment
//   SYS_SRV  — professional & local services
//   SYS_OPP  — tenders & business opportunities
//   SYS_PROD — products (default)
const (
	// ── Announcement subtype root categories (SYS_EMP / SYS_SRV / SYS_OPP) ──────

	// CatJobVacancy is the root category for employer-posted job openings.
	CatJobVacancy = 3396

	// CatRecruitment is the root category for company bulk-hire announcements.
	CatRecruitment = 3456

	// CatProfessionalAvailability is the root for freelancers/professionals
	// advertising their own availability ("I am available for work").
	CatProfessionalAvailability = 1020000

	// CatServiceAnnouncement is the root for businesses advertising a service offer.
	CatServiceAnnouncement = 32

	// CatBusinessOpportunity is the root for tenders, joint ventures, partnerships.
	CatBusinessOpportunity = 1020103

	// CatEvent is the root for conferences, workshops, community events.
	CatEvent = 1605

	// CatCommunityNotice is the catch-all for public notices with no other subtype.
	CatCommunityNotice = 2097

	// ── Profession-specific job categories (SYS_EMP) ─────────────────────────────

	CatJobSoftwareEngineer    = 3481
	CatJobAccountant          = 3422
	CatJobElectrician         = 3471 // used for both electrician & plumber jobs
	CatJobGraphicDesigner     = 3407
	CatJobDriver              = 3486
	CatJobTeacher             = 3476
	CatJobHealthcare          = 3441
	CatJobCivilEngineer       = 3417
	CatJobSalesMarketing      = 3461
	CatJobSecurity            = 3466
	CatJobHospitality         = 3446
	CatJobCleaning            = 3412

	// ── Profession-specific service/freelance categories (SYS_SRV) ───────────────

	CatSrvSoftwareDev         = 1191
	CatSrvElectrician         = 1208
	CatSrvPlumber             = 1244
	CatSrvGraphicDesigner     = 2626
	CatSrvSalesMarketing      = 1020077
	CatSrvCleaning            = 889

	// ── Product brand-hint categories (SYS_PROD) ─────────────────────────────────

	// CatLaptops is the category for laptops (Dell, HP, Lenovo, Asus, Acer, Apple MacBook).
	CatLaptops = 3529

	// CatDesktopPC is the category for desktop/gaming PCs.
	CatDesktopPC = 1392

	// CatCameras is the category for photography cameras (Canon, Nikon).
	CatCameras = 12

	// CatCarsVehicles is the root category for cars and motor vehicles.
	CatCarsVehicles = 14

	// CatPowerTools is the root category for power tools (Bosch, Makita, DeWalt).
	CatPowerTools = 3623

	// CatFootwear is the root category for shoes (Nike, Adidas).
	CatFootwear = 29

	// CatSofas is the category for sofas and couches.
	CatSofas = 2063
)

// AnnouncementCategoryIDs returns the full set of category IDs used by the
// announcement subtype system. Used by impact analysis and category rename guards.
func AnnouncementCategoryIDs() []int {
	return []int{
		CatJobVacancy,
		CatRecruitment,
		CatProfessionalAvailability,
		CatServiceAnnouncement,
		CatBusinessOpportunity,
		CatEvent,
		CatCommunityNotice,
		CatJobSoftwareEngineer,
		CatJobAccountant,
		CatJobElectrician,
		CatJobGraphicDesigner,
		CatJobDriver,
		CatJobTeacher,
		CatJobHealthcare,
		CatJobCivilEngineer,
		CatJobSalesMarketing,
		CatJobSecurity,
		CatJobHospitality,
		CatJobCleaning,
		CatSrvSoftwareDev,
		CatSrvElectrician,
		CatSrvPlumber,
		CatSrvGraphicDesigner,
		CatSrvSalesMarketing,
		CatSrvCleaning,
	}
}
