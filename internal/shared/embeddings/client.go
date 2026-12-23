package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pgvector/pgvector-go"
)

const (
	ExpectedEmbeddingDimensions = 384
	defaultPythonAPIURL         = "http://127.0.0.1:8001"
	defaultHTTPTimeout          = 10 * time.Second
)

type embedRequest struct {
	Text string `json:"text"`
}

type embedResponse struct {
	Embedding []float32 `json:"embedding"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	baseURL := strings.TrimSpace(os.Getenv("PHYTON_API"))
	if baseURL == "" {
		baseURL = strings.TrimSpace(os.Getenv("PYTHON_API"))
	}
	if baseURL == "" {
		baseURL = defaultPythonAPIURL
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

func (c *Client) Embed(ctx context.Context, text string) (pgvector.Vector, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return pgvector.Vector{}, errors.New("texto vacío para generar embedding")
	}

	payload, err := json.Marshal(embedRequest{Text: trimmed})
	if err != nil {
		return pgvector.Vector{}, err
	}

	endpoint := fmt.Sprintf("%s/embed", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return pgvector.Vector{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return pgvector.Vector{}, fmt.Errorf("error conectando con PHYTON_API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return pgvector.Vector{}, fmt.Errorf("PHYTON_API respondió status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var decoded embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return pgvector.Vector{}, fmt.Errorf("error decodificando respuesta de PHYTON_API: %w", err)
	}

	if len(decoded.Embedding) != ExpectedEmbeddingDimensions {
		return pgvector.Vector{}, fmt.Errorf("dimensión de embedding inesperada: %d (esperada %d)", len(decoded.Embedding), ExpectedEmbeddingDimensions)
	}

	return pgvector.NewVector(decoded.Embedding), nil
}
