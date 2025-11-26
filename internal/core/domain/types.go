package domain

// Tender represents a parsed tender document
type Tender struct {
	ID                    string                 `json:"id"`
	Title                 string                 `json:"title"`
	RawContent            string                 `json:"raw_content"`
	ExtractedRequirements []Requirement          `json:"extracted_requirements"`
	Status                string                 `json:"status"` // Pending, Analyzed, Failed
}

// Requirement represents a specific requirement extracted from a tender
type Requirement struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Category    string `json:"category"` // e.g., "Mandatory", "Technical", "Budget"
	Weight      int    `json:"weight"`   // Importance 1-10
}

// CompanyAsset represents a piece of knowledge about the company
type CompanyAsset struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

// MatchResult represents the outcome of matching a tender against company assets
type MatchResult struct {
	TenderID     string        `json:"tender_id"`
	OverallScore float64       `json:"overall_score"`
	Details      []MatchDetail `json:"details"`
}

// MatchDetail represents the match for a single requirement
type MatchDetail struct {
	RequirementID string  `json:"requirement_id"`
	IsMatch       bool    `json:"is_match"`
	Score         float64 `json:"score"`
	Reasoning     string  `json:"reasoning"`
	Evidence      string  `json:"evidence"` // Quote from company asset
}
