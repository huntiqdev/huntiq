package ai

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/repository"
)

type AIService struct {
	supervisor  *PythonSupervisor
	productTool *ProductSearchTool
	trendTool   *TrendTool
}

func NewAIService(supervisor *PythonSupervisor, productRepo *repository.ProductRepo, searchRepo *repository.SearchRepo) *AIService {
	return &AIService{
		supervisor:  supervisor,
		productTool: NewProductSearchTool(productRepo),
		trendTool:   NewTrendTool(productRepo, searchRepo),
	}
}

func isFastDeterministicIntent(intent string) bool {
	switch intent {
	case "GREETING", "COMPLIMENT", "APPRECIATION", "ACKNOWLEDGEMENT", "GOODBYE", "CAPABILITY_QUESTION", "USER_PRIVACY_PROTECTION":
		return true
	default:
		return false
	}
}

func (s *AIService) ProcessQuestion(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	trimmed := strings.TrimSpace(req.Message)
	if trimmed == "" {
		return nil, fmt.Errorf("question cannot be empty")
	}

	t0 := time.Now()

	// 1. Single Lightweight Routing & Pre-Gemini Domain Validation via Python Engine
	classifyRes, err := s.supervisor.Classify(ctx, ClassifyRequest{
		Message:  trimmed,
		Language: req.Language,
		History:  req.History,
	})
	if err != nil {
		return nil, fmt.Errorf("classification error: %w", err)
	}

	// 2. Reject Out-of-Domain Inquiries Locally (0 Gemini Calls, 0 DB Queries)
	if !classifyRes.IsAllowed {
		return &ChatResponse{
			Reply:            classifyRes.InstantReply,
			Language:         classifyRes.Language,
			Intent:           classifyRes.Intent,
			Path:             classifyRes.Path,
			IsOutOfDomain:    true,
			FallbackUsed:     false,
			TokensUsed:       0,
			LatencyMs:        time.Since(t0).Milliseconds(),
			SuggestedQueries: classifyRes.SuggestedQueries,
		}, nil
	}

	// 3. Strict Security Privacy Protection (Deterministic block for user credential / PII scraping)
	if classifyRes.Intent == "USER_PRIVACY_PROTECTION" && classifyRes.InstantReply != "" {
		return &ChatResponse{
			Reply:            classifyRes.InstantReply,
			Language:         classifyRes.Language,
			Intent:           classifyRes.Intent,
			Path:             "PATH_ADVISORY",
			IsOutOfDomain:    false,
			FallbackUsed:     false,
			TokensUsed:       0,
			LatencyMs:        time.Since(t0).Milliseconds(),
			SuggestedQueries: classifyRes.SuggestedQueries,
		}, nil
	}

	// 4. Product Database Authority: Retrieve real database listings when path is search or filters present
	var cards []ListingCard
	if classifyRes.Path == "PATH_SEARCH" || classifyRes.BrowseAll || classifyRes.SearchTerm != "" || classifyRes.ListingType != "" || classifyRes.Condition != "" || classifyRes.MinPrice != nil || classifyRes.MaxPrice != nil {
		cards, _ = s.productTool.SearchListings(ctx, classifyRes.SearchTerm, classifyRes.MinPrice, classifyRes.MaxPrice, classifyRes.ListingType, classifyRes.Condition, 6)
	}

	// 5. Daily Marketplace Intelligence (Top categories & searches)
	trendSummary := s.trendTool.GetTrendSummary(ctx)

	// 6. Python Gemini Orchestration: Send prompt augmented with authoritative DB listings
	pyChatReq := PythonChatRequest{
		Message:      trimmed,
		Language:     classifyRes.Language,
		History:      req.History,
		Listings:     cards,
		TrendSummary: trendSummary,
		ListingType:  classifyRes.ListingType,
		Condition:    classifyRes.Condition,
		BrowseAll:    classifyRes.BrowseAll,
	}

	chatRes, err := s.supervisor.Chat(ctx, pyChatReq)
	if err != nil {
		// Fallback to instant reply if available during supervisor/Gemini failure
		if classifyRes.InstantReply != "" {
			return &ChatResponse{
				Reply:            classifyRes.InstantReply,
				Language:         classifyRes.Language,
				Intent:           classifyRes.Intent,
				Path:             classifyRes.Path,
				IsOutOfDomain:    false,
				FallbackUsed:     true,
				TokensUsed:       0,
				LatencyMs:        time.Since(t0).Milliseconds(),
				SuggestedQueries: classifyRes.SuggestedQueries,
				Listings:         cards,
			}, nil
		}
		return nil, fmt.Errorf("chat processing error: %w", err)
	}

	// 7. Attach Real Database Listing Cards and Query-Scoped Browse Links
	chatRes.Listings = cards
	chatRes.LatencyMs = time.Since(t0).Milliseconds()

	// Compute query-scoped browse URL so users can view all matching items without mixing catalog
	var browseParams []string
	cleanSearch := strings.TrimSpace(classifyRes.SearchTerm)
	if cleanSearch != "" {
		browseParams = append(browseParams, "search="+url.QueryEscape(cleanSearch))
	}
	if classifyRes.ListingType != "" {
		browseParams = append(browseParams, "type="+url.QueryEscape(classifyRes.ListingType))
	}
	if classifyRes.Condition != "" {
		browseParams = append(browseParams, "condition="+url.QueryEscape(classifyRes.Condition))
	}
	if classifyRes.MinPrice != nil {
		browseParams = append(browseParams, fmt.Sprintf("min_price=%.0f", *classifyRes.MinPrice))
	}
	if classifyRes.MaxPrice != nil {
		browseParams = append(browseParams, fmt.Sprintf("max_price=%.0f", *classifyRes.MaxPrice))
	}

	if len(browseParams) > 0 {
		chatRes.BrowseURL = "/products?" + strings.Join(browseParams, "&")
		chatRes.BrowseLabel = formatBrowseLabel(classifyRes.Language, cleanSearch, classifyRes.ListingType)
	} else if classifyRes.BrowseAll {
		chatRes.BrowseURL = "/products"
		chatRes.BrowseLabel = formatBrowseLabel(classifyRes.Language, "", "")
	}

	return chatRes, nil
}

func formatBrowseLabel(lang, term, listingType string) string {
	cleanTerm := strings.TrimSpace(term)
	isRent := strings.ToLower(listingType) == "rent"

	switch strings.ToLower(lang) {
	case "am":
		if cleanTerm != "" {
			if isRent {
				return fmt.Sprintf("ተጨማሪ '%s' የኪራይ እቃዎችን ይመልከቱ", cleanTerm)
			}
			return fmt.Sprintf("ተጨማሪ '%s' በገበያ ላይ ይመልከቱ", cleanTerm)
		}
		if isRent {
			return "ተጨማሪ የኪራይ እቃዎችን ይመልከቱ"
		}
		return "ተጨማሪ የገበያ እቃዎችን ይመልከቱ"

	case "ti":
		if cleanTerm != "" {
			if isRent {
				return fmt.Sprintf("ተወሳኺ '%s' ናይ ክራይ ንብረታት ርኣዩ", cleanTerm)
			}
			return fmt.Sprintf("ተወሳኺ '%s' ኣብ ዕዳጋ ርኣዩ", cleanTerm)
		}
		if isRent {
			return "ተወሳኺ ናይ ክራይ ንብረታት ርኣዩ"
		}
		return "ተወሳኺ ናይ ዕዳጋ ንብረታት ርኣዩ"

	case "or", "om":
		if cleanTerm != "" {
			if isRent {
				return fmt.Sprintf("Dabalataan '%s' kireeffamaa ilaalaa", cleanTerm)
			}
			return fmt.Sprintf("Dabalataan '%s' gabaa irratti ilaalaa", cleanTerm)
		}
		if isRent {
			return "Meeshaalee kireeffamaa dabalataa ilaalaa"
		}
		return "Meeshaalee gabaa dabalataan ilaalaa"

	default: // en
		if cleanTerm != "" {
			if isRent {
				return fmt.Sprintf("Browse more '%s' rentals", cleanTerm)
			}
			return fmt.Sprintf("Browse more '%s' in marketplace", cleanTerm)
		}
		if isRent {
			return "Browse more rentals"
		}
		return "Browse more matching items"
	}
}

func (s *AIService) Health(ctx context.Context) error {
	return s.supervisor.healthCheck(ctx)
}

func (s *AIService) Translate(ctx context.Context, req TranslateRequest) (*TranslateResponse, error) {
	trimmed := strings.TrimSpace(req.Text)
	if trimmed == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}
	return s.supervisor.Translate(ctx, TranslateRequest{
		Text:     trimmed,
		FromLang: req.FromLang,
	})
}
