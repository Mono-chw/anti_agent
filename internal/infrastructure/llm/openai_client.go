package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"anti_agent/config"
	"anti_agent/internal/core/domain"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type OpenAIClient struct {
	llm llms.Model
}

func NewOpenAIClient(cfg *config.Config) (*OpenAIClient, error) {
	llm, err := openai.New(
		openai.WithToken(cfg.LLM.APIKey),
		openai.WithModel(cfg.LLM.Model),
	)
	if err != nil {
		return nil, err
	}
	return &OpenAIClient{llm: llm}, nil
}

func (c *OpenAIClient) ExtractRequirements(ctx context.Context, text string) ([]domain.Requirement, error) {
	prompt := fmt.Sprintf(`
You are an expert tender analyst. Your job is to extract key requirements from the following tender document text.
Return a JSON array of objects with fields: "id" (string), "description" (string), "category" (string: Mandatory, Technical, Budget), "weight" (int: 1-10).

Text:
%s

JSON Output:
`, text)

	completion, err := c.llm.Call(ctx, prompt, llms.WithTemperature(0.0))
	if err != nil {
		return nil, err
	}

	// Clean up markdown code blocks if present
	cleanJSON := strings.TrimPrefix(completion, "```json")
	cleanJSON = strings.TrimPrefix(cleanJSON, "```")
	cleanJSON = strings.TrimSuffix(cleanJSON, "```")

	var reqs []domain.Requirement
	if err := json.Unmarshal([]byte(cleanJSON), &reqs); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w, response: %s", err, completion)
	}

	return reqs, nil
}

func (c *OpenAIClient) EvaluateMatch(ctx context.Context, req domain.Requirement, assets []domain.CompanyAsset) (domain.MatchDetail, error) {
	// Simple RAG context construction
	var contextBuilder strings.Builder
	for _, asset := range assets {
		contextBuilder.WriteString(fmt.Sprintf("- %s\n", asset.Content))
	}

	prompt := fmt.Sprintf(`
Requirement: %s (Category: %s)

Company Capabilities:
%s

Task: Evaluate if the company capabilities satisfy the requirement.
Return a JSON object with fields: "is_match" (bool), "score" (float: 0.0-1.0), "reasoning" (string), "evidence" (string).
`, req.Description, req.Category, contextBuilder.String())

	completion, err := c.llm.Call(ctx, prompt, llms.WithTemperature(0.0))
	if err != nil {
		return domain.MatchDetail{}, err
	}

	cleanJSON := strings.TrimPrefix(completion, "```json")
	cleanJSON = strings.TrimPrefix(cleanJSON, "```")
	cleanJSON = strings.TrimSuffix(cleanJSON, "```")

	var detail domain.MatchDetail
	if err := json.Unmarshal([]byte(cleanJSON), &detail); err != nil {
		return domain.MatchDetail{}, fmt.Errorf("failed to parse LLM response: %w", err)
	}
	detail.RequirementID = req.ID

	return detail, nil
}
