package builtin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/monelogics/ml-graph/tools"
)

// HTTPClient provides HTTP request capabilities
func HTTPClient() *tools.ToolBuilder {
	return tools.NewToolBuilder("http_request").
		Description("Makes HTTP requests to web endpoints").
		Category("network").
		Tags("http", "web", "api", "request").
		Version("1.0.0").
		Function(func(ctx context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
			// Parse arguments
			urlStr, ok := args["url"].(string)
			if !ok {
				return nil, fmt.Errorf("url must be a string")
			}

			method := "GET"
			if m, ok := args["method"].(string); ok {
				method = strings.ToUpper(m)
			}

			var body io.Reader
			if bodyData, ok := args["body"]; ok && bodyData != nil {
				switch b := bodyData.(type) {
				case string:
					body = strings.NewReader(b)
				case map[string]interface{}:
					jsonData, err := json.Marshal(b)
					if err != nil {
						return nil, fmt.Errorf("failed to marshal JSON body: %w", err)
					}
					body = bytes.NewReader(jsonData)
				default:
					return nil, fmt.Errorf("body must be string or object")
				}
			}

			headers := make(map[string]string)
			if h, ok := args["headers"].(map[string]interface{}); ok {
				for k, v := range h {
					if str, ok := v.(string); ok {
						headers[k] = str
					}
				}
			}

			timeout := 30 * time.Second
			if t, ok := args["timeout"].(float64); ok {
				timeout = time.Duration(t) * time.Second
			}

			// Create request
			req, err := http.NewRequestWithContext(ctx, method, urlStr, body)
			if err != nil {
				return nil, fmt.Errorf("failed to create request: %w", err)
			}

			// Set headers
			for k, v := range headers {
				req.Header.Set(k, v)
			}

			// Set default content type for JSON body
			if body != nil && req.Header.Get("Content-Type") == "" {
				if _, ok := args["body"].(map[string]interface{}); ok {
					req.Header.Set("Content-Type", "application/json")
				}
			}

			// Create client with timeout
			client := &http.Client{
				Timeout: timeout,
			}

			// Make request
			resp, err := client.Do(req)
			if err != nil {
				return nil, fmt.Errorf("request failed: %w", err)
			}
			defer resp.Body.Close()

			// Read response body
			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				return nil, fmt.Errorf("failed to read response: %w", err)
			}

			// Parse JSON response if possible
			var responseData interface{}
			if resp.Header.Get("Content-Type") != "" &&
				strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
				if err := json.Unmarshal(respBody, &responseData); err == nil {
					// Successfully parsed JSON
				} else {
					responseData = string(respBody)
				}
			} else {
				responseData = string(respBody)
			}

			result := map[string]interface{}{
				"status_code": resp.StatusCode,
				"headers":     resp.Header,
				"body":        responseData,
				"url":         resp.Request.URL.String(),
			}

			return &tools.ToolResult{
				Success: true,
				Data:    result,
			}, nil
		}).
		StringParameter("url", "The URL to make the request to").Required().Add().
		StringParameter("method", "HTTP method (GET, POST, PUT, DELETE, etc.)").Default("GET").Add().
		ObjectParameter("body", "Request body (string or JSON object)").Add().
		ObjectParameter("headers", "HTTP headers as key-value pairs").Add().
		NumberParameter("timeout", "Request timeout in seconds").Default(30.0).Min(1).Max(300).Add().
		Capability(tools.CapabilityNetworkAccess).
		Permission(tools.PermissionNetworkAccess).
		ReturnSchema("object", "HTTP response with status_code, headers, body, and url").
		Example("GET Request", "Make a simple GET request", map[string]interface{}{
			"url":    "https://httpbin.org/get",
			"method": "GET",
		}, map[string]interface{}{
			"status_code": 200,
			"body":        "...",
		}).
		Example("POST Request", "Make a POST request with JSON body", map[string]interface{}{
			"url":    "https://httpbin.org/post",
			"method": "POST",
			"body": map[string]interface{}{
				"name": "John",
				"age":  30,
			},
			"headers": map[string]interface{}{
				"User-Agent": "ml-graph/1.0",
			},
		}, map[string]interface{}{
			"status_code": 200,
			"body":        "...",
		})
}

// URLValidator validates and parses URLs
func URLValidator() *tools.ToolBuilder {
	return tools.NewToolBuilder("url_validator").
		Description("Validates and parses URLs").
		Category("network").
		Tags("url", "validation", "parsing").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			urlStr, ok := args["url"].(string)
			if !ok {
				return nil, fmt.Errorf("url must be a string")
			}

			parsedURL, err := url.Parse(urlStr)
			if err != nil {
				return map[string]interface{}{
					"valid": false,
					"error": err.Error(),
				}, nil
			}

			result := map[string]interface{}{
				"valid":    true,
				"scheme":   parsedURL.Scheme,
				"host":     parsedURL.Host,
				"path":     parsedURL.Path,
				"query":    parsedURL.RawQuery,
				"fragment": parsedURL.Fragment,
			}

			if parsedURL.User != nil {
				result["username"] = parsedURL.User.Username()
			}

			return result, nil
		}).
		StringParameter("url", "The URL to validate and parse").Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("object", "URL validation result with parsed components").
		Example("Valid URL", "Parse a valid URL", map[string]interface{}{
			"url": "https://example.com:8080/path?param=value#section",
		}, map[string]interface{}{
			"valid":  true,
			"scheme": "https",
			"host":   "example.com:8080",
			"path":   "/path",
			"query":  "param=value",
		})
}

// RegisterHTTPTools registers all HTTP-related tools
func RegisterHTTPTools() error {
	tools := []*tools.ToolBuilder{
		HTTPClient(),
		URLValidator(),
	}

	for _, tool := range tools {
		if err := tool.Register(); err != nil {
			return fmt.Errorf("failed to register HTTP tool: %w", err)
		}
	}

	return nil
}
