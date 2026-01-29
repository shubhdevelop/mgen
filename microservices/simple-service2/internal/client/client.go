package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// BillingClient handles communication with billing-service
type BillingClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
	tracer     trace.Tracer
	authSecret string
	serviceName string
}

// NewBillingClient creates a new BillingClient
func NewBillingClient(baseURL string, authSecret string, logger *zap.Logger, tracer trace.Tracer) *BillingClient {
	return &BillingClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5000 * time.Millisecond,
		},
		logger:      logger,
		tracer:      tracer,
		authSecret:  authSecret,
		serviceName: "simple-service2",
	}
}


func (c *BillingClient) GetBillingStatus(ctx context.Context, user_id string) (string, error) {
	ctx, span := c.tracer.Start(ctx, "BillingClient.GetBillingStatus")
	defer span.End()

	// Build URL
	path := "/billing/{user_id}"
	
	path = strings.ReplaceAll(path, "{user_id}", user_id)
	
	url := c.baseURL + path

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add HMAC authentication
	
	signature := c.computeHMAC("GET", path)
	req.Header.Set("X-Service-Signature", signature)
	req.Header.Set("X-Service-Name", c.serviceName)
	

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("request failed", zap.Error(err))
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Error("request returned error", 
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(body)),
		)
		return "", fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	return string(body), nil
	
}


func (c *BillingClient) computeHMAC(method, path string) string {
	payload := fmt.Sprintf("%s:%s:%s", method, path, c.serviceName)
	h := hmac.New(sha256.New, []byte(c.authSecret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}


