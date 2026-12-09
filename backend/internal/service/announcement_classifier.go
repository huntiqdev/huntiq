package service

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

type subtypeSpec struct {
	Code       string
	LabelEn    string
	LabelAm    string
	CategoryID int
	EntitySlug string
	AttrSlugs  []string
}

// announcementSubtypeSpecs maps subtype codes to their routing metadata.
// CategoryID values come from models.CategoryIDs constants — do NOT put raw
// integers here. If a category ID changes, update models/category_ids.go only.
var announcementSubtypeSpecs = map[string]subtypeSpec{
	"job_vacancy": {
		Code:       "job_vacancy",
		LabelEn:    "Job Vacancy",
		LabelAm:    "ክፍት የስራ ቦታ",
		CategoryID: models.CatJobVacancy,
		EntitySlug: "company-recruitment",
		AttrSlugs:  []string{"profession", "organization_name", "employment_type", "skills", "experience_years", "salary_range", "application_deadline", "application_method"},
	},
	"recruitment": {
		Code:       "recruitment",
		LabelEn:    "Company Recruitment",
		LabelAm:    "የኩባንያ ቅጥር",
		CategoryID: models.CatRecruitment,
		EntitySlug: "company-recruitment",
		AttrSlugs:  []string{"organization_name", "profession", "number_of_openings", "employment_type", "skills", "requirements", "application_deadline", "application_method"},
	},
	"professional_availability": {
		Code:       "professional_availability",
		LabelEn:    "Professional Availability",
		LabelAm:    "የባለሙያ ዝግጁነት",
		CategoryID: models.CatProfessionalAvailability,
		EntitySlug: "software-engineer",
		AttrSlugs:  []string{"profession", "skills", "experience_years", "service_area", "availability", "application_method"},
	},
	"service_announcement": {
		Code:       "service_announcement",
		LabelEn:    "Service Announcement",
		LabelAm:    "የአገልግሎት ማስታወቂያ",
		CategoryID: models.CatServiceAnnouncement,
		EntitySlug: "house-cleaning-service",
		AttrSlugs:  []string{"organization_name", "profession", "service_mode", "service_area", "skills", "salary_range", "application_method"},
	},
	"business_opportunity": {
		Code:       "business_opportunity",
		LabelEn:    "Business Opportunity",
		LabelAm:    "የንግድ እድል",
		CategoryID: models.CatBusinessOpportunity,
		EntitySlug: "business-opportunity",
		AttrSlugs:  []string{"business_sector", "opportunity_type", "organization_name", "requirements", "application_deadline", "application_method"},
	},
	"event": {
		Code:       "event",
		LabelEn:    "Event",
		LabelAm:    "ዝግጅት",
		CategoryID: models.CatEvent,
		EntitySlug: "public-event",
		AttrSlugs:  []string{"event_type", "event_date", "organizer", "service_area", "registration_info"},
	},
	"community_notice": {
		Code:       "community_notice",
		LabelEn:    "Community / Public Notice",
		LabelAm:    "የማህበረሰብ ማስታወቂያ",
		CategoryID: models.CatCommunityNotice,
		EntitySlug: "community-notice",
		AttrSlugs:  []string{"organization_name", "service_area", "application_deadline", "registration_info"},
	},
}

type professionMatch struct {
	Keywords      []string
	Profession    string
	JobCategoryID int
	ProCategoryID int
	EntitySlug    string
}

// knownProfessions maps keyword signals to profession-specific category IDs.
// All IDs reference models.CategoryIDs constants — no raw integers here.
var knownProfessions = []professionMatch{
	{Keywords: []string{"software engineer", "developer", "programmer", "software dev", "backend", "frontend", "full stack", "ሶፍትዌር"}, Profession: "Software Engineer", JobCategoryID: models.CatJobSoftwareEngineer, ProCategoryID: models.CatSrvSoftwareDev, EntitySlug: "software-engineer"},
	{Keywords: []string{"accountant", "accounting", "bookkeeper", "auditor", "finance", "የሂሳብ", "አካውንታንት", "herrega"}, Profession: "Accountant", JobCategoryID: models.CatJobAccountant, ProCategoryID: models.CatJobAccountant, EntitySlug: "accountant"},
	{Keywords: []string{"electrician", "electrical", "wiring technician", "ኤሌክትሪሻን", "ኤሌክትሪክ"}, Profession: "Electrician", JobCategoryID: models.CatJobElectrician, ProCategoryID: models.CatSrvElectrician, EntitySlug: "electrician"},
	{Keywords: []string{"plumber", "plumbing", "pipe", "ቧንቧ"}, Profession: "Plumber", JobCategoryID: models.CatJobElectrician, ProCategoryID: models.CatSrvPlumber, EntitySlug: "plumber"},
	{Keywords: []string{"graphic designer", "designer", "ui/ux", "illustrator", "ዲዛይነር"}, Profession: "Graphic Designer", JobCategoryID: models.CatJobGraphicDesigner, ProCategoryID: models.CatSrvGraphicDesigner, EntitySlug: "freelance-graphic-designer"},
	{Keywords: []string{"driver", "chauffeur", "truck driver", "ሹፌር"}, Profession: "Driver", JobCategoryID: models.CatJobDriver, ProCategoryID: models.CatJobDriver},
	{Keywords: []string{"teacher", "tutor", "instructor", "lecturer", "መምህር"}, Profession: "Teacher / Instructor", JobCategoryID: models.CatJobTeacher, ProCategoryID: models.CatJobTeacher},
	{Keywords: []string{"nurse", "doctor", "pharmacist", "medical", "ነርስ", "ዶክተር"}, Profession: "Healthcare Professional", JobCategoryID: models.CatJobHealthcare, ProCategoryID: models.CatJobHealthcare},
	{Keywords: []string{"civil engineer", "architect", "construction engineer", "structural engineer"}, Profession: "Civil / Construction Engineer", JobCategoryID: models.CatJobCivilEngineer, ProCategoryID: models.CatJobCivilEngineer},
	{Keywords: []string{"sales", "marketing", "business development"}, Profession: "Sales & Marketing Specialist", JobCategoryID: models.CatJobSalesMarketing, ProCategoryID: models.CatSrvSalesMarketing},
	{Keywords: []string{"security", "guard"}, Profession: "Security Personnel", JobCategoryID: models.CatJobSecurity, ProCategoryID: models.CatJobSecurity},
	{Keywords: []string{"chef", "cook", "waiter", "hospitality"}, Profession: "Hospitality Specialist", JobCategoryID: models.CatJobHospitality, ProCategoryID: models.CatJobHospitality},
	{Keywords: []string{"house cleaner", "cleaning", "housekeeping", "maid"}, Profession: "Cleaning & Facility Specialist", JobCategoryID: models.CatJobCleaning, ProCategoryID: models.CatSrvCleaning, EntitySlug: "house-cleaning-service"},
}

func isWordBoundary(s string, idx int, before bool) bool {
	if before {
		if idx <= 0 {
			return true
		}
		r, _ := utf8.DecodeLastRuneInString(s[:idx])
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	if idx >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[idx:])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if n == "" {
			continue
		}
		start := 0
		for {
			pos := strings.Index(s[start:], n)
			if pos == -1 {
				break
			}
			abs := start + pos
			// Short single ASCII words require word boundaries so "expo" does not match "export".
			if !strings.ContainsRune(n, ' ') && len(n) <= 8 && n[0] < 128 {
				if isWordBoundary(s, abs, true) && isWordBoundary(s, abs+len(n), false) {
					return true
				}
			} else {
				return true
			}
			start = abs + len(n)
		}
	}
	return false
}

// resolveAnnouncementClassification detects nuanced announcement intent (job vs recruitment vs
// professional availability vs service vs business opportunity vs event vs community notice)
// without blindly assuming every profession means a job vacancy.
func (s *ClassificationService) resolveAnnouncementClassification(
	ctx context.Context,
	resp *models.ClassifyProductResponse,
	req models.ClassifyProductRequest,
	normalized, detectedLang string,
) {
	explicitSubtype := strings.ToLower(strings.TrimSpace(req.Subtype))
	prefilled := resp.PrefilledAttributes
	if prefilled == nil {
		prefilled = make(map[string]interface{})
	}

	var matchedProf *professionMatch
	for i := range knownProfessions {
		if containsAny(normalized, knownProfessions[i].Keywords...) {
			matchedProf = &knownProfessions[i]
			prefilled["profession"] = matchedProf.Profession
			break
		}
	}

	// Syntactic & contextual frame scoring
	isEventSignal := containsAny(normalized, "event", "events", "conference", "workshop", "meetup", "seminar", "festival", "expo", "exhibition", "symposium", "forum", "networking event", "ዝግጅት", "ኩነት", "qophii")
	isBizSignal := containsAny(normalized, "business partner", "partner needed", "seeking partner", "seeking project partner", "project partner", "partnership", "joint venture", "business opportunity", "investment opportunity", "franchise", "distributor", "distributorship", "tender", "procurement", "rfp", "investor", "co-founder", "ሽርክና", "አጋርነት", "ጨረታ", "carraa daldalaa")
	isServiceAvailSignal := containsAny(normalized, "company provides", "we provide", "our company offers", "provides installation", "installation services", "management service available", "service available", "services available", "repair service", "cleaning service", "consulting service", "agency offers", "አገልግሎት እንሰጣለን", "tajaajila")
	isRecruitmentSignal := containsAny(normalized, "is hiring", "we are hiring", "are hiring", "recruiting", "recruitment", "multiple openings", "openings", "positions", "staffing", "hiring drive", "ቅጥር", "እየቀጠረ", "qacarrii")
	isVacancySignal := containsAny(normalized, "wanted", "vacancy", "vacancies", "job opening", "we need", "need a ", "need an ", "looking to hire", "looking for a ", "seeking a ", "to hire", "hire an ", "hire a ", "ክፍት የስራ ቦታ", "ይፈለጋል")
	isProAvailSignal := containsAny(normalized, "available for work", "i am available", "i'm available", "i am a ", "i am an ", "available as", "freelance", "freelancer", "for hire", "seeking job", "seeking work", "open for work", "my portfolio", "ready for work", "ዝግጁ ነኝ", "ስራ ፈላጊ", "ፍሪላንስ")
	if !isProAvailSignal && !isServiceAvailSignal && strings.Contains(normalized, "available") {
		// e.g. "Electrician available" vs "Apartment management service available"
		if matchedProf != nil {
			isProAvailSignal = true
		}
	}
	if containsAny(normalized, "freelance", "freelancer") {
		prefilled["employment_type"] = "Freelance / Contract"
		prefilled["availability"] = "Freelance / By Project"
	} else if containsAny(normalized, "part time", "part-time") {
		prefilled["employment_type"] = "Part-Time"
	} else if containsAny(normalized, "full time", "full-time") {
		prefilled["employment_type"] = "Full-Time"
	}

	// Determine primary subtype + ambiguity
	chosenSubtype := ""
	highConfidenceSignal := true
	if spec, ok := announcementSubtypeSpecs[explicitSubtype]; ok {
		chosenSubtype = spec.Code
	} else if isBizSignal {
		chosenSubtype = "business_opportunity"
	} else if isEventSignal {
		chosenSubtype = "event"
	} else if isServiceAvailSignal {
		chosenSubtype = "service_announcement"
	} else if isRecruitmentSignal {
		chosenSubtype = "recruitment"
	} else if isProAvailSignal {
		chosenSubtype = "professional_availability"
	} else if isVacancySignal {
		chosenSubtype = "job_vacancy"
	} else if matchedProf != nil {
		// Bare profession name without action/context -> disambiguate cleanly!
		chosenSubtype = "professional_availability"
		highConfidenceSignal = false
		resp.IsAmbiguous = true
		resp.ClarificationPrompt = "Do you want to advertise your availability as a professional, announce a company service, or post a job vacancy?"
	} else if containsAny(normalized, "job", "career", "work", "internship") {
		chosenSubtype = "job_vacancy"
	} else {
		chosenSubtype = "community_notice"
		highConfidenceSignal = false
	}

	spec := announcementSubtypeSpecs[chosenSubtype]
	resp.AnnouncementSubtype = spec.Code
	if detectedLang == "am" && spec.LabelAm != "" {
		resp.AnnouncementSubtypeLabel = spec.LabelAm
	} else {
		resp.AnnouncementSubtypeLabel = spec.LabelEn
	}

	// Provide editable alternative subtype options
	allSubtypes := []string{
		"job_vacancy",
		"recruitment",
		"professional_availability",
		"service_announcement",
		"business_opportunity",
		"event",
		"community_notice",
	}
	opts := make([]models.AnnouncementSubtypeOption, 0, len(allSubtypes))
	for _, code := range allSubtypes {
		sp := announcementSubtypeSpecs[code]
		opts = append(opts, models.AnnouncementSubtypeOption{
			Code:    sp.Code,
			LabelEn: sp.LabelEn,
			LabelAm: sp.LabelAm,
		})
	}
	resp.RecommendedSubtypes = opts

	// Determine best canonical category & entity for this announcement subtype
	targetCatID := spec.CategoryID
	targetEntitySlug := spec.EntitySlug
	if matchedProf != nil {
		if chosenSubtype == "job_vacancy" || chosenSubtype == "recruitment" {
			targetCatID = matchedProf.JobCategoryID
		} else {
			targetCatID = matchedProf.ProCategoryID
		}
		if matchedProf.EntitySlug != "" {
			targetEntitySlug = matchedProf.EntitySlug
		}
	}

	if targetCatID > 0 && s.hierarchyRepo != nil {
		if cat, err := s.hierarchyRepo.GetByID(ctx, targetCatID, detectedLang); err == nil && cat != nil &&
			selectableListingCategory(ctx, s.hierarchyRepo, cat.ID, req.ClassificationSystemCode) {
			resp.HasMatch = true
			resp.PrimaryCategory = cat
		}
	}
	if resp.PrimaryCategory == nil && req.ClassificationSystemCode != "" && s.hierarchyRepo != nil {
		if matches, err := s.hierarchyRepo.SearchLeafCategories(ctx, normalized, detectedLang, 8, req.ClassificationSystemCode); err == nil {
			for _, match := range matches {
				resp.Candidates = append(resp.Candidates, models.CategoryIntentCandidate{
					ID: match.ID, Name: match.Name, NameEn: match.NameEn, NameAm: match.NameAm,
					NameOm: match.NameOm, NameTi: match.NameTi,
					ClassificationSystemCode: match.ClassificationSystemCode, NeedsReview: match.NeedsReview,
					Slug: match.Slug, Level: match.Level, Path: match.Path, Hierarchy: match.Hierarchy,
					Breadcrumbs: match.Breadcrumbs, Score: match.Score, MatchSource: "SCOPED_ANNOUNCEMENT_SEARCH",
				})
			}
		}
		if len(resp.Candidates) > 0 {
			resp.IsAmbiguous = true
			resp.ClarificationPrompt = "Choose a category from the selected classification system before publishing."
			resp.ConfidenceTier = "LOW"
			resp.MatchLevel = "ANNOUNCEMENT_CATEGORY_CONFIRMATION"
		}
	}
	if targetEntitySlug != "" && s.entityRepo != nil {
		if ent, err := s.entityRepo.GetEntityBySlug(ctx, targetEntitySlug); err == nil && ent != nil {
			resp.CanonicalEntity = ent
		}
	}

	if highConfidenceSignal {
		resp.ConfidenceTier = "HIGH"
		resp.MatchLevel = "ANNOUNCEMENT_CONTEXT"
	} else {
		resp.ConfidenceTier = "MEDIUM"
		resp.MatchLevel = "ANNOUNCEMENT_AMBIGUOUS"
	}

	// Load ONLY relevant attributes for the chosen subtype from attribute_definitions
	if s.attributeRepo != nil && len(spec.AttrSlugs) > 0 {
		if attrs, err := s.attributeRepo.GetAttributesBySlugs(ctx, spec.AttrSlugs); err == nil && len(attrs) > 0 {
			resp.ApplicableAttributes = attrs
		}
	}

	if len(prefilled) > 0 {
		resp.PrefilledAttributes = prefilled
	}
}
