package openrouter

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "strings"
    "time"
)

type Client struct {
    APIKey  string
    BaseURL string
    Model   string
    HTTP    *http.Client
}




func NewClient() (*Client, error) {
    key := os.Getenv("OPENROUTER_API_KEY")

    if key == "" {
        return nil, fmt.Errorf("OPENROUTER_API_KEY is missing")
    }

    model := os.Getenv("OPENROUTER_MODEL")
    if model == "" {
        return nil, fmt.Errorf("OPENROUTER_MODEL is missing")
    }

    baseURL := os.Getenv("OPENROUTER_BASE_URL")
    if baseURL == "" {
        baseURL = "https://openrouter.ai/api/v1"
    }

    return &Client{
        APIKey:  key,
        BaseURL: strings.TrimRight(baseURL, "/"),
        Model:   model,
        HTTP: &http.Client{
            Timeout: 90 * time.Second,
        },
    }, nil
}

func (c *Client) Chat(
    ctx context.Context,
    req ChatRequest,
) (*ChatResponse, error) {

    body, err := json.Marshal(req)
    if err != nil {
        return nil, err
    }

    request, err := http.NewRequestWithContext(
        ctx,
        http.MethodPost,
        c.BaseURL+"/chat/completions",
        bytes.NewReader(body),
    )
    if err != nil {
        return nil, err
    }

    request.Header.Set(
        "Authorization",
        "Bearer "+c.APIKey,
    )

    request.Header.Set(
        "Content-Type",
        "application/json",
    )

    resp, err := c.HTTP.Do(request)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
        return nil, fmt.Errorf(
            "openrouter returned HTTP %d",
            resp.StatusCode,
        )
    }

    var result ChatResponse

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if len(result.Choices) == 0 {
        return nil, fmt.Errorf("empty model response")
    }

    return &result, nil
}