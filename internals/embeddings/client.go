package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.superlinked.com"
	defaultModel   = "BAAI/bge-m3"
)

type Config struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

type Client struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

type Input struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Vector struct {
	ID         string    `json:"id"`
	Dimensions int       `json:"dims"`
	DType      string    `json:"dtype"`
	Values     []float32 `json:"values"`
}

type encodeRequest struct {
	Items []Input `json:"items"`
}

type encodeResponse struct {
	Model string `json:"model"`
	Items []struct {
		ID    string `json:"id"`
		Dense struct {
			Dimensions int       `json:"dims"`
			DType      string    `json:"dtype"`
			Values     []float32 `json:"values"`
		} `json:"dense"`
	} `json:"items"`
}

func NewClient(config Config) (*Client, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("SIE API key is required")
	}

	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		config.Model = defaultModel
	}

	if config.Timeout <= 0 {
		config.Timeout = 180 * time.Second
	}

	config.BaseURL = strings.TrimRight(config.BaseURL, "/")

	if _, err := url.ParseRequestURI(config.BaseURL); err != nil {
		return nil, fmt.Errorf("invalid SIE base URL: %w", err)
	}

	return &Client{
		baseURL: config.BaseURL,
		apiKey:  config.APIKey,
		model:   config.Model,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

func NewClientFromEnv() (*Client, error) {
    apiKey := os.Getenv("SIE_API_KEY")
    if apiKey == "" {
        return nil, fmt.Errorf("SIE_API_KEY environment variable is not set")
    }

    return NewClient(Config{
        APIKey:  apiKey,
        BaseURL: os.Getenv("SIE_BASE_URL"),
        Model:   os.Getenv("SIE_MODEL"),
    })
}

func (c *Client) Encode(
	ctx context.Context,
	inputs []Input,
) ([]Vector, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	for i, input := range inputs {
		if strings.TrimSpace(input.ID) == "" {
			return nil, fmt.Errorf("input %d has an empty ID", i)
		}

		if strings.TrimSpace(input.Text) == "" {
			return nil, fmt.Errorf("input %s has empty text", input.ID)
		}
	}

	payload, err := json.Marshal(encodeRequest{
		Items: inputs,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal encode request: %w", err)
	}

	endpoint := fmt.Sprintf(
		"%s/v1/encode/%s",
		c.baseURL,
		c.model,
	)

	body, err := c.postWithRetry(ctx, endpoint, payload)
	if err != nil {
		return nil, err
	}

	var response encodeResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode SIE response: %w", err)
	}

	if len(response.Items) != len(inputs) {
		return nil, fmt.Errorf(
			"SIE returned %d embeddings for %d inputs",
			len(response.Items),
			len(inputs),
		)
	}

	vectors := make([]Vector, 0, len(response.Items))

	for _, item := range response.Items {
		if item.ID == "" {
			return nil, fmt.Errorf("SIE returned an embedding without an ID")
		}

		if len(item.Dense.Values) == 0 {
			return nil, fmt.Errorf(
				"SIE returned an empty dense embedding for %s",
				item.ID,
			)
		}

		if item.Dense.Dimensions != len(item.Dense.Values) {
			return nil, fmt.Errorf(
				"dimension mismatch for %s: declared %d, received %d",
				item.ID,
				item.Dense.Dimensions,
				len(item.Dense.Values),
			)
		}

		vectors = append(vectors, Vector{
			ID:         item.ID,
			Dimensions: item.Dense.Dimensions,
			DType:      item.Dense.DType,
			Values:     item.Dense.Values,
		})
	}

	return vectors, nil
}

func (c *Client) postWithRetry(
	ctx context.Context,
	endpoint string,
	payload []byte,
) ([]byte, error) {
	const maxAttempts = 3

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			endpoint,
			bytes.NewReader(payload),
		)
		if err != nil {
			return nil, fmt.Errorf("create SIE request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			return nil, fmt.Errorf("send SIE request: %w", err)
		}

		responseBody, readErr := io.ReadAll(
			io.LimitReader(resp.Body, 32<<20),
		)
		resp.Body.Close()

		if readErr != nil {
			return nil, fmt.Errorf("read SIE response: %w", readErr)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return responseBody, nil
		}

		if (resp.StatusCode == http.StatusTooManyRequests ||
			resp.StatusCode == http.StatusServiceUnavailable) &&
			attempt < maxAttempts {

			wait, ok := retryDelay(resp.Header.Get("Retry-After"))
			if ok {
				timer := time.NewTimer(wait)

				select {
				case <-ctx.Done():
					timer.Stop()
					return nil, ctx.Err()

				case <-timer.C:
					continue
				}
			}
		}

		return nil, fmt.Errorf(
			"SIE request failed: HTTP %d: %s",
			resp.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	return nil, fmt.Errorf("SIE request exhausted retries")
}

func retryDelay(value string) (time.Duration, bool) {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds < 0 {
		return 0, false
	}

	return time.Duration(seconds) * time.Second, true
}
