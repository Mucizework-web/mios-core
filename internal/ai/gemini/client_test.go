package gemini

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"google.golang.org/genai"
)

func TestNewClientFromEnvMissingKey(t *testing.T) {
	_ = os.Unsetenv("GEMINI_API_KEY")

	client, err := NewClientFromEnv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !client.disabled {
		t.Fatal("client should be disabled when GEMINI_API_KEY is missing")
	}
}

func TestAnalyzeWithoutAPIKey(t *testing.T) {
	_ = os.Unsetenv("GEMINI_API_KEY")

	client, err := NewClientFromEnv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	report, err := client.Analyze(context.Background(), AuditInput{Network: "solana-devnet"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Status != "NO_API_KEY" {
		t.Fatalf("expected NO_API_KEY, got %s", report.Status)
	}
}

func TestAnalyzeParsesValidJSON(t *testing.T) {
	client := &Client{
		apiKey:   "test-key",
		model:    "gemini-test",
		disabled: false,
		generateFn: func(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
			payload, _ := json.Marshal(AuditReport{
				Status:          "REVIEWED",
				Confidence:      0.95,
				Findings:        []string{"Kanıtlar tutarlı"},
				RiskFlags:       []string{"DÜŞÜK"},
				EvidenceGaps:    []string{},
				Recommendations: []string{"İzlemeye devam"},
			})
			return &genai.GenerateContentResponse{
				Candidates: []*genai.Candidate{
					{
						Content: &genai.Content{
							Parts: []*genai.Part{
								{Text: string(payload)},
							},
						},
					},
				},
			}, nil
		},
	}

	report, err := client.Analyze(context.Background(), AuditInput{Network: "solana-devnet"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Status != "REVIEWED" {
		t.Fatalf("expected REVIEWED, got %s", report.Status)
	}
	if report.Confidence != 0.95 {
		t.Fatalf("expected confidence 0.95, got %f", report.Confidence)
	}
	if len(report.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(report.Findings))
	}
}

func TestAnalyzeHandlesMalformedResponse(t *testing.T) {
	client := &Client{
		apiKey:   "test-key",
		model:    "gemini-test",
		disabled: false,
		generateFn: func(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
			return &genai.GenerateContentResponse{
				Candidates: []*genai.Candidate{
					{
						Content: &genai.Content{
							Parts: []*genai.Part{
								{Text: "Bu bir JSON değil"},
							},
						},
					},
				},
			}, nil
		},
	}

	report, err := client.Analyze(context.Background(), AuditInput{Network: "solana-devnet"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Status != "PARSER_ERROR" {
		t.Fatalf("expected PARSER_ERROR, got %s", report.Status)
	}
}

func TestAnalyzeNoKeyDoesNotBreak(t *testing.T) {
	_ = os.Unsetenv("GEMINI_API_KEY")

	client, err := NewClientFromEnv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	report, err := client.Analyze(context.Background(), AuditInput{Network: "solana-devnet"})
	if err != nil {
		t.Fatalf("analyze should not break execution: %v", err)
	}

	if report.Status != "NO_API_KEY" {
		t.Fatalf("expected NO_API_KEY, got %s", report.Status)
	}
}
