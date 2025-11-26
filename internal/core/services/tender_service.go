package services

import (
	"context"
	"fmt"
	"time"

	"anti_agent/internal/core/domain"
	"anti_agent/internal/core/ports"
	"github.com/google/uuid"
)

type TenderServiceImpl struct {
	parser      ports.DocumentParser
	llm         ports.LLMService
	vectorStore ports.VectorStore
}

func NewTenderService(p ports.DocumentParser, l ports.LLMService, v ports.VectorStore) *TenderServiceImpl {
	return &TenderServiceImpl{
		parser:      p,
		llm:         l,
		vectorStore: v,
	}
}

func (s *TenderServiceImpl) UploadTender(ctx context.Context, filePath string) (*domain.Tender, error) {
	// 1. Parse
	text, err := s.parser.Parse(ctx, filePath)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// 2. Create Tender Object
	tender := &domain.Tender{
		ID:         uuid.New().String(),
		Title:      "Uploaded Tender " + time.Now().Format(time.RFC3339), // Placeholder title
		RawContent: text,
		Status:     "Pending",
	}

	// 3. Extract Requirements (could be async)
	reqs, err := s.llm.ExtractRequirements(ctx, text)
	if err != nil {
		return nil, fmt.Errorf("extraction error: %w", err)
	}
	tender.ExtractedRequirements = reqs
	tender.Status = "Analyzed"

	return tender, nil
}

func (s *TenderServiceImpl) AnalyzeTender(ctx context.Context, tenderID string) (*domain.MatchResult, error) {
	// In a real app, we would fetch the tender from a DB.
	// Here we assume the tender is passed in or we just mock it for the flow.
	// For the MVP, let's assume this method is called immediately after UploadTender 
	// and we might need to change the signature or store state.
	
	// TODO: Implement persistence to fetch tender by ID.
	return nil, fmt.Errorf("not implemented: persistence layer missing")
}

// AnalyzeTenderDirect is a helper for the MVP to analyze a tender object directly
func (s *TenderServiceImpl) AnalyzeTenderDirect(ctx context.Context, tender *domain.Tender) (*domain.MatchResult, error) {
	result := &domain.MatchResult{
		TenderID: tender.ID,
		Details:  make([]domain.MatchDetail, 0),
	}

	var totalScore float64
	var count int

	for _, req := range tender.ExtractedRequirements {
		// 1. Search for relevant company assets
		assets, err := s.vectorStore.SearchSimilar(ctx, req.Description, 3)
		if err != nil {
			return nil, fmt.Errorf("vector search error: %w", err)
		}

		// 2. Evaluate Match
		match, err := s.llm.EvaluateMatch(ctx, req, assets)
		if err != nil {
			return nil, fmt.Errorf("evaluation error: %w", err)
		}

		result.Details = append(result.Details, match)
		totalScore += match.Score
		count++
	}

	if count > 0 {
		result.OverallScore = totalScore / float64(count)
	}

	return result, nil
}
