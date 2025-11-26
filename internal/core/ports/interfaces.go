package ports

import (
	"context"
	"anti_agent/internal/core/domain"
)

// DocumentParser defines how to parse files into text
type DocumentParser interface {
	Parse(ctx context.Context, filePath string) (string, error)
}

// LLMService defines interaction with Large Language Models
type LLMService interface {
	ExtractRequirements(ctx context.Context, text string) ([]domain.Requirement, error)
	EvaluateMatch(ctx context.Context, req domain.Requirement, assets []domain.CompanyAsset) (domain.MatchDetail, error)
}

// VectorStore defines interaction with the vector database
type VectorStore interface {
	StoreAsset(ctx context.Context, asset domain.CompanyAsset) error
	SearchSimilar(ctx context.Context, query string, limit int) ([]domain.CompanyAsset, error)
}

// TenderService defines the main business logic
type TenderService interface {
	UploadTender(ctx context.Context, filePath string) (*domain.Tender, error)
	AnalyzeTender(ctx context.Context, tenderID string) (*domain.MatchResult, error)
}
