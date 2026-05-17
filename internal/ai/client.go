package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type FrameRequest struct {
	CameraID  string `json:"camera_id"`
	Timestamp int64  `json:"timestamp"`
}

type FrameResponse struct {
	CameraID       string  `json:"camera_id"`
	ThreatDetected bool    `json:"threat_detected"`
	Confidence     float64 `json:"confidence"`
	Label          string  `json:"label"`
	ProcessedAt    int64   `json:"processed_at"`
}

// Client calls the Python AI inference service over HTTP.
type Client struct {
	base string
	http *http.Client
}

func NewClient(addr string) *Client {
	return &Client{
		base: "http://" + addr,
		http: &http.Client{Timeout: 45 * time.Millisecond},
	}
}

func (c *Client) Analyze(ctx context.Context, req FrameRequest) (*FrameResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	r, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/analyze", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ai service: status %d", resp.StatusCode)
	}

	var result FrameResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}
