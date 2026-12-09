package service

import (
	"context"
	"testing"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

func TestDetectLanguageAndNormalizePreservesTitle(t *testing.T) {
	cases := []struct {
		raw       string
		preferred string
		wantLang  string
		wantTitle string
		wantNorm  string
	}{
		{"  Samsung Galaxy S25  ", "en", "en", "Samsung Galaxy S25", "samsung galaxy s25"},
		{"ስልክ", "en", "am", "ስልክ", "ስልክ"},
		{"Bilbila", "en", "om", "Bilbila", "bilbila"},
		{"ተሌፎን ኣብ ኣዲስ", "en", "ti", "ተሌፎን ኣብ ኣዲስ", "ተሌፎን ኣብ ኣዲስ"},
		{"ስልክ", "ti", "ti", "ስልክ", "ስልክ"},
	}

	for _, tc := range cases {
		preserved, normalized, lang := DetectLanguageAndNormalize(tc.raw, tc.preferred)
		if preserved != tc.wantTitle {
			t.Fatalf("preserved title mismatch for %q: got %q, want %q", tc.raw, preserved, tc.wantTitle)
		}
		if normalized != tc.wantNorm {
			t.Fatalf("normalized query mismatch for %q: got %q, want %q", tc.raw, normalized, tc.wantNorm)
		}
		if lang != tc.wantLang {
			t.Fatalf("detected language mismatch for %q (%s): got %q, want %q", tc.raw, tc.preferred, lang, tc.wantLang)
		}
	}
}

func TestExtractBrandAndModelForDevices(t *testing.T) {
	brand, model, concept, subtype, osHint, _, _, _ := extractBrandAndModel("Samsung Galaxy S25", "samsung galaxy s25")
	if brand != "Samsung" {
		t.Fatalf("expected Samsung brand, got %q", brand)
	}
	if model != "Galaxy S25" {
		t.Fatalf("expected Galaxy S25 model, got %q", model)
	}
	if concept != "smartphone" || subtype != "android-smartphones" || osHint != "Android" {
		t.Fatalf("unexpected semantic breakdown: concept=%q subtype=%q os=%q", concept, subtype, osHint)
	}

	brand, model, concept, _, _, _, _, catID := extractBrandAndModel("Gaming PC", "gaming pc")
	if concept != "desktop pc" || catID != 1392 {
		t.Fatalf("expected gaming pc -> desktop pc (1392), got concept=%q catID=%d (brand=%q model=%q)", concept, catID, brand, model)
	}

	brand, model, concept, _, osHint, _, _, catID = extractBrandAndModel("Apple MacBook Pro M3", "apple macbook pro m3")
	if brand != "Apple" || osHint != "macOS" || catID != 3529 || concept != "laptop" {
		t.Fatalf("expected MacBook Pro -> Apple laptop macOS (3529), got brand=%q os=%q catID=%d concept=%q model=%q", brand, osHint, catID, concept, model)
	}
}

func TestClassifyListingInputDefaultsAndAmbiguity(t *testing.T) {
	svc := NewClassificationService(nil)

	resp, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
		Query:    "Samsung Galaxy S25",
		Activity: "sale",
		Lang:     "en",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.PreservedTitle != "Samsung Galaxy S25" {
		t.Fatalf("expected PreservedTitle unchanged, got %q", resp.PreservedTitle)
	}
	if resp.DetectedBrand != "Samsung" || resp.DetectedModel != "Galaxy S25" {
		t.Fatalf("expected Samsung + Galaxy S25, got brand=%q model=%q", resp.DetectedBrand, resp.DetectedModel)
	}
	if resp.PrefilledAttributes["brand"] != "Samsung" || resp.PrefilledAttributes["operating_system"] != "Android" {
		t.Fatalf("expected prefilled brand/os, got %#v", resp.PrefilledAttributes)
	}
	if resp.SuggestedCorrection != "" {
		t.Fatalf("expected no typo correction for brand+model query, got %q", resp.SuggestedCorrection)
	}

	ambResp, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
		Query:    "apple",
		Activity: "sale",
		Lang:     "en",
	})
	if err != nil {
		t.Fatalf("unexpected ambiguity error: %v", err)
	}
	if !ambResp.IsAmbiguous || ambResp.ClarificationPrompt == "" {
		t.Fatalf("expected apple without tech qualifier to be flagged ambiguous")
	}
	mouseResp, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
		Query: "mouse", Activity: "sale", Lang: "en",
	})
	if err != nil || !mouseResp.IsAmbiguous || mouseResp.ClarificationPrompt == "" {
		t.Fatalf("expected ambiguous mouse clarification prompt, got err=%v resp=%+v", err, mouseResp)
	}
	drillResp, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
		Query: "drill", Activity: "sale", Lang: "en",
	})
	if err != nil || !drillResp.IsAmbiguous || drillResp.ClarificationPrompt == "" {
		t.Fatalf("expected ambiguous drill clarification prompt, got err=%v resp=%+v", err, drillResp)
	}
	iphoneResp, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
		Query: "Apple iPhone 15 Pro", Activity: "sale", Lang: "en",
	})
	if err != nil || iphoneResp.IsAmbiguous || iphoneResp.DetectedBrand != "Apple" {
		t.Fatalf("expected Apple iPhone 15 Pro to disambiguate cleanly as Apple electronics, got err=%v resp=%+v", err, iphoneResp)
	}
}

func TestPart9InputRoleDistinction(t *testing.T) {
	svc := NewClassificationService(nil)

	condRes, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{Query: "Used", Activity: "sale", Lang: "en"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if condRes.InputRole != "condition" || condRes.DetectedCondition != "used" || condRes.PrimaryCategory != nil {
		t.Fatalf("expected 'Used' to be condition-only with no category, got role=%q cond=%q cat=%v", condRes.InputRole, condRes.DetectedCondition, condRes.PrimaryCategory)
	}

	attrRes, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{Query: "256 GB", Activity: "sale", Lang: "en"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if attrRes.InputRole != "attribute" || attrRes.PrefilledAttributes["storage_gb"] != "256GB" || attrRes.PrimaryCategory != nil {
		t.Fatalf("expected '256 GB' to be attribute-only with no category, got role=%q attrs=%v cat=%v", attrRes.InputRole, attrRes.PrefilledAttributes, attrRes.PrimaryCategory)
	}

	brandRes, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{Query: "Samsung", Activity: "sale", Lang: "en"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if brandRes.InputRole != "brand" || !brandRes.IsBrandOnly || brandRes.DetectedBrand != "Samsung" {
		t.Fatalf("expected 'Samsung' brand-only role, got role=%q brandOnly=%v brand=%q", brandRes.InputRole, brandRes.IsBrandOnly, brandRes.DetectedBrand)
	}

	typoBrandRes, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{Query: "Samsng", Activity: "sale", Lang: "en"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if typoBrandRes.DetectedBrand != "Samsung" || typoBrandRes.SuggestedCorrection != "Samsung" {
		t.Fatalf("expected 'Samsng' typo recovery to Samsung, got brand=%q fix=%q", typoBrandRes.DetectedBrand, typoBrandRes.SuggestedCorrection)
	}
}

func TestAnnouncementContextualClassificationDistinction(t *testing.T) {
	svc := NewClassificationService(nil)

	cases := []struct {
		query       string
		wantSubtype string
		wantProf    string
		wantAmbig   bool
	}{
		{"Software engineer wanted", "job_vacancy", "Software Engineer", false},
		{"Electrician available for work", "professional_availability", "Electrician", false},
		{"Our company is hiring accountants", "recruitment", "Accountant", false},
		{"Freelance graphic designer", "professional_availability", "Graphic Designer", false},
		{"Construction company seeking project partners", "business_opportunity", "", false},
		{"Business partner needed for coffee export", "business_opportunity", "", false},
		{"Public community event", "event", "", false},
		{"We need a plumber", "job_vacancy", "Plumber", false},
		{"I am a plumber and available for work", "professional_availability", "Plumber", false},
		{"Our plumbing company provides installation services", "service_announcement", "Plumber", false},
		{"Apartment management service available", "service_announcement", "", false},
		{"Plumber", "professional_availability", "Plumber", true},
	}

	for _, tc := range cases {
		res, err := svc.ClassifyListingInput(context.Background(), models.ClassifyProductRequest{
			Query:    tc.query,
			Activity: "announce",
			Lang:     "en",
		})
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.query, err)
		}
		if res.AnnouncementSubtype != tc.wantSubtype {
			t.Fatalf("%q: got subtype %q, want %q", tc.query, res.AnnouncementSubtype, tc.wantSubtype)
		}
		if tc.wantProf != "" && res.PrefilledAttributes["profession"] != tc.wantProf {
			t.Fatalf("%q: got profession %v, want %q", tc.query, res.PrefilledAttributes["profession"], tc.wantProf)
		}
		if res.IsAmbiguous != tc.wantAmbig {
			t.Fatalf("%q: got IsAmbiguous=%v, want %v", tc.query, res.IsAmbiguous, tc.wantAmbig)
		}
	}
}
