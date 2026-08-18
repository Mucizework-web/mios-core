package solscan

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Client struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewClient() *Client {
	base := os.Getenv("SOLSCAN_API_URL")
	if base == "" {
		base = "https://api.solscan.io"
	}
	return &Client{
		baseURL: base,
		apiKey:  os.Getenv("SOLSCAN_API_KEY"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type Transfer struct {
	TransID  string `json:"trans_id"`
	BlockID  int64  `json:"block_id"`
	BlockTime int64 `json:"block_time"`
	From     string `json:"from_address"`
	To       string `json:"to_address"`
	Token    string `json:"token_address"`
	Amount   string `json:"amount"`
	Flow     string `json:"flow"`
}

type crossCheckResponse struct {
	Success bool       `json:"success"`
	Data    []Transfer `json:"data"`
}

func (c *Client) GetTransfersByAccount(account string, pageSize int) ([]Transfer, error) {
	url := fmt.Sprintf("%s/v2.0/account/transfer?account=%s&page=1&page_size=%d", c.baseURL, account, pageSize)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		resp, err := c.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 429 {
			lastErr = fmt.Errorf("rate limited")
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("solscan error %d: %s", resp.StatusCode, string(body))
		}

		var parsed crossCheckResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, err
		}
		return parsed.Data, nil
	}
	return nil, fmt.Errorf("solscan unavailable after retries: %w", lastErr)
}

func (c *Client) CrossCheck(signature string, from, to, amount string) (string, error) {
	transfers, err := c.GetTransfersByAccount(from, 50)
	if err != nil {
		return "UNAVAILABLE", err
	}
	for _, tr := range transfers {
		if tr.TransID == signature && tr.To == to && tr.Amount == amount {
			return "PASS", nil
		}
	}
	return "FAIL", nil
}
