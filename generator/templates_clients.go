package generator

func (g *Generator) generateClients() error {
	tmpl := `package client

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

	"go.uber.org/zap"
	"go.opentelemetry.io/otel/trace"
)

{{range $dep := .Dependencies}}
// BillingClient handles communication with {{$dep.Service}}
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
			Timeout: {{$dep.TimeoutMs}} * time.Millisecond,
		},
		logger:      logger,
		tracer:      tracer,
		authSecret:  authSecret,
		serviceName: "{{$.Service.Name}}",
	}
}

{{range $method := $dep.Methods}}
func (c *BillingClient) {{$method.Name}}(ctx context.Context{{if $method.Params.Path}}{{range $param, $type := $method.Params.Path}}, {{$param}} {{goType $type}}{{end}}{{end}}) ({{if eq $method.Response.Type "string"}}string{{else}}*{{$method.Response.Type}}{{end}}, error) {
	ctx, span := c.tracer.Start(ctx, "BillingClient.{{$method.Name}}")
	defer span.End()

	// Build URL
	path := "{{$method.Path}}"
	{{range $param, $type := $method.Params.Path}}
	path = strings.ReplaceAll(path, "{{printf "{%s}" $param}}", {{$param}})
	{{end}}
	url := c.baseURL + path

	// Create request
	req, err := http.NewRequestWithContext(ctx, "{{$method.Method}}", url, nil)
	if err != nil {
		return {{if eq $method.Response.Type "string"}}""{{else}}nil{{end}}, fmt.Errorf("failed to create request: %w", err)
	}

	// Add HMAC authentication
	{{if eq $dep.Auth "service"}}
	signature := c.computeHMAC("{{$method.Method}}", path)
	req.Header.Set("X-Service-Signature", signature)
	req.Header.Set("X-Service-Name", c.serviceName)
	{{end}}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("request failed", zap.Error(err))
		return {{if eq $method.Response.Type "string"}}""{{else}}nil{{end}}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Error("request returned error", 
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(body)),
		)
		return {{if eq $method.Response.Type "string"}}""{{else}}nil{{end}}, fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	{{if eq $method.Response.Type "string"}}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	return string(body), nil
	{{else}}
	// For non-string responses, would need JSON decoding
	return nil, fmt.Errorf("non-string response types not fully implemented")
	{{end}}
}
{{end}}

func (c *BillingClient) computeHMAC(method, path string) string {
	payload := fmt.Sprintf("%s:%s:%s", method, path, c.serviceName)
	h := hmac.New(sha256.New, []byte(c.authSecret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

{{end}}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/client/client.go", content)
}
