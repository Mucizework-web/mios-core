package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"google.golang.org/genai"
)

const (
	// defaultModel, Gemini denetimleri için öntanımlı modeldir.
	defaultModel = "gemini-1.5-flash"
)

// Client, salt-okunur Gemini denetçi sarmalayıcıdır.
type Client struct {
	apiKey     string
	model      string
	disabled   bool
	genai      *genai.Client
	generateFn func(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error)
}

// NewClientFromEnv, GEMINI_API_KEY çevre değişkenini okuyarak yeni bir
// denetçi istemcisi oluşturur. API anahtarı yoksa istemci devre dışıdır
// ve çağrılar mevcut MIOS akışını bozmadan NO_API_KEY raporu döndürür.
func NewClientFromEnv(ctx context.Context) (*Client, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = defaultModel
	}

	c := &Client{
		apiKey:   apiKey,
		model:    model,
		disabled: apiKey == "",
	}

	if apiKey != "" {
		genaiClient, err := genai.NewClient(ctx, &genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		})
		if err != nil {
			return nil, fmt.Errorf("gemini istemcisi oluşturulamadı: %w", err)
		}
		c.genai = genaiClient
	}

	return c, nil
}

// Analyze, verilen kanıt paketini Gemini ile inceler ve yapılandırılmış
// bir denetim raporu döndürür. Bu fonksiyon imza, fon transferi veya
// broadcast yapmaz; yalnızca okur.
func (c *Client) Analyze(ctx context.Context, input AuditInput) (AuditReport, error) {
	if c.disabled {
		return AuditReport{
			Status:          "NO_API_KEY",
			Confidence:      0,
			Findings:        []string{"GEMINI_API_KEY tanımlı değil; denetim atlandı"},
			RiskFlags:       []string{"GEMINI_EKSIK"},
			EvidenceGaps:    []string{"API anahtarı olmadan harici denetim yapılamadı"},
			Recommendations: []string{"Denetim için GEMINI_API_KEY çevre değişkenini ayarlayın"},
		}, nil
	}

	prompt := buildPrompt(input)
	contents := []*genai.Content{
		genai.NewContentFromText(prompt, genai.RoleUser),
	}

	var resp *genai.GenerateContentResponse
	var err error

	if c.generateFn != nil {
		resp, err = c.generateFn(ctx, c.model, contents, nil)
	} else {
		resp, err = c.genai.Models.GenerateContent(ctx, c.model, contents, nil)
	}
	if err != nil {
		return AuditReport{}, fmt.Errorf("gemini çağrısı başarısız: %w", err)
	}

	return parseResponse(resp)
}

// buildPrompt, denetim girdisini Gemini için denetim talimatına çevirir.
func buildPrompt(input AuditInput) string {
	raw, _ := json.Marshal(input)
	return fmt.Sprintf(`Sen MIOS blockchain settlement denetçisisin. Sadece verilen kanıtları okuyarak değerlendirme yap; işlem imzalama, fon transferi veya broadcast yetkin yok.

Kanıt paketi:
%s

Şu JSON şemasına göre yanıt ver; ekleme yapma:
{
  "status": "REVIEWED" veya "REJECTED" veya "UNCERTAIN",
  "confidence": 0.0 ile 1.0 arasında,
  "findings": ["kısa bulgu 1", ...],
  "risk_flags": ["risk 1", ...],
  "evidence_gaps": ["eksik kanit 1", ...],
  "recommendations": ["öneri 1", ...]
}

Not: status=REVIEWED, blockchain SUCCESS anlamına gelmez. MQI yüksek olsa da ekonomik zarar (örn. net_revenue negatif) olabilir; bunu uygun şekilde yorumla.`, string(raw))
}

// parseResponse, Gemini metin çıktısını AuditReport'a dönüştürür.
func parseResponse(resp *genai.GenerateContentResponse) (AuditReport, error) {
	text := strings.TrimSpace(resp.Text())
	if text == "" {
		return AuditReport{}, fmt.Errorf("gemini boş yanıt döndürdü")
	}

	// Yanıt markdown kod bloğu içindeyse temizle.
	if strings.HasPrefix(text, "```json") {
		text = strings.TrimPrefix(text, "```json")
		text = strings.TrimSuffix(text, "```")
		text = strings.TrimSpace(text)
	} else if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```")
		text = strings.TrimSuffix(text, "```")
		text = strings.TrimSpace(text)
	}

	var report AuditReport
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		return AuditReport{
			Status:          "PARSER_ERROR",
			Confidence:      0,
			Findings:        []string{text},
			RiskFlags:       []string{"GEMINI_PARSE_HATASI"},
			EvidenceGaps:    []string{"Yanıt yapılandırılmış JSON formatında değil"},
			Recommendations: []string{"Gemini prompt şablonunu ve çıktısını gözden geçirin"},
		}, nil
	}

	return report, nil
}
