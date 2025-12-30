package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// SecurityTest represents a security test case
type SecurityTest struct {
	Name        string
	Method      string
	URL         string
	Headers     map[string]string
	Body        interface{}
	ExpectedCode int
	Description string
}

// SecurityTestResult represents the result of a security test
type SecurityTestResult struct {
	Test     SecurityTest
	Passed   bool
	Response *http.Response
	Error    error
	Message  string
}

func main() {
	fmt.Println("=== Chat Backend Security Testing ===")
	
	baseURL := "http://localhost:8080"
	
	// Security test cases
	tests := []SecurityTest{
		// Input validation tests
		{
			Name:        "SQL Injection in Query Parameter",
			Method:      "GET",
			URL:         baseURL + "/rooms?search=' OR 1=1 --",
			ExpectedCode: 400,
			Description: "Should reject SQL injection attempts in query parameters",
		},
		{
			Name:        "XSS in Query Parameter",
			Method:      "GET", 
			URL:         baseURL + "/rooms?search=<script>alert('xss')</script>",
			ExpectedCode: 400,
			Description: "Should reject XSS attempts in query parameters",
		},
		{
			Name:        "Oversized Request Body",
			Method:      "POST",
			URL:         baseURL + "/auth/register",
			Body:        map[string]string{"username": strings.Repeat("a", 2000000)}, // 2MB
			ExpectedCode: 413,
			Description: "Should reject oversized request bodies",
		},
		{
			Name:        "Missing User-Agent Header",
			Method:      "GET",
			URL:         baseURL + "/health",
			Headers:     map[string]string{"User-Agent": ""},
			ExpectedCode: 400,
			Description: "Should require User-Agent header",
		},
		{
			Name:        "Suspicious User-Agent",
			Method:      "GET",
			URL:         baseURL + "/health",
			Headers:     map[string]string{"User-Agent": "curl/7.68.0"},
			ExpectedCode: 403,
			Description: "Should block suspicious user agents",
		},
		{
			Name:        "Invalid Content-Type",
			Method:      "POST",
			URL:         baseURL + "/auth/register",
			Headers:     map[string]string{"Content-Type": "text/plain"},
			Body:        "invalid content",
			ExpectedCode: 415,
			Description: "Should reject invalid content types",
		},
		
		// Authentication security tests
		{
			Name:        "Weak Password Registration",
			Method:      "POST",
			URL:         baseURL + "/auth/register",
			Headers:     map[string]string{"Content-Type": "application/json"},
			Body: map[string]string{
				"username": "testuser",
				"email":    "test@example.com",
				"password": "123456", // Weak password
			},
			ExpectedCode: 400,
			Description: "Should reject weak passwords",
		},
		{
			Name:        "Reserved Username Registration",
			Method:      "POST",
			URL:         baseURL + "/auth/register",
			Headers:     map[string]string{"Content-Type": "application/json"},
			Body: map[string]string{
				"username": "admin", // Reserved username
				"email":    "test@example.com",
				"password": "StrongP@ss123",
			},
			ExpectedCode: 400,
			Description: "Should reject reserved usernames",
		},
		{
			Name:        "Invalid Email Format",
			Method:      "POST",
			URL:         baseURL + "/auth/register",
			Headers:     map[string]string{"Content-Type": "application/json"},
			Body: map[string]string{
				"username": "testuser",
				"email":    "invalid-email",
				"password": "StrongP@ss123",
			},
			ExpectedCode: 400,
			Description: "Should reject invalid email formats",
		},
		{
			Name:        "Missing Authorization Header",
			Method:      "GET",
			URL:         baseURL + "/users/profile",
			ExpectedCode: 401,
			Description: "Should require authorization for protected endpoints",
		},
		{
			Name:        "Invalid Authorization Format",
			Method:      "GET",
			URL:         baseURL + "/users/profile",
			Headers:     map[string]string{"Authorization": "InvalidFormat token"},
			ExpectedCode: 401,
			Description: "Should reject invalid authorization header format",
		},
		{
			Name:        "Malformed JWT Token",
			Method:      "GET",
			URL:         baseURL + "/users/profile",
			Headers:     map[string]string{"Authorization": "Bearer invalid.jwt.token"},
			ExpectedCode: 401,
			Description: "Should reject malformed JWT tokens",
		},
		
		// Rate limiting tests
		{
			Name:        "Rate Limit Test",
			Method:      "POST",
			URL:         baseURL + "/auth/login",
			Headers:     map[string]string{"Content-Type": "application/json"},
			Body: map[string]string{
				"email":    "test@example.com",
				"password": "wrongpassword",
			},
			ExpectedCode: 429, // After multiple attempts
			Description: "Should rate limit authentication attempts",
		},
		
		// Security headers tests
		{
			Name:        "Security Headers Check",
			Method:      "GET",
			URL:         baseURL + "/health",
			Headers:     map[string]string{"User-Agent": "SecurityTest/1.0"},
			ExpectedCode: 200,
			Description: "Should include security headers in response",
		},
	}
	
	// Run tests
	results := make([]SecurityTestResult, 0, len(tests))
	passed := 0
	
	for i, test := range tests {
		fmt.Printf("\n[%d/%d] Running: %s\n", i+1, len(tests), test.Name)
		fmt.Printf("Description: %s\n", test.Description)
		
		result := runSecurityTest(test)
		results = append(results, result)
		
		if result.Passed {
			fmt.Printf("✅ PASSED\n")
			passed++
		} else {
			fmt.Printf("❌ FAILED: %s\n", result.Message)
		}
		
		// Add delay between tests to avoid overwhelming the server
		time.Sleep(100 * time.Millisecond)
	}
	
	// Special rate limiting test (multiple requests)
	fmt.Printf("\n[%d/%d] Running: Rate Limiting Stress Test\n", len(tests)+1, len(tests)+1)
	rateLimitPassed := testRateLimiting(baseURL)
	if rateLimitPassed {
		fmt.Printf("✅ PASSED\n")
		passed++
	} else {
		fmt.Printf("❌ FAILED\n")
	}
	
	// Print summary
	fmt.Printf("\n=== Security Test Summary ===\n")
	fmt.Printf("Total Tests: %d\n", len(tests)+1)
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", len(tests)+1-passed)
	fmt.Printf("Success Rate: %.1f%%\n", float64(passed)/float64(len(tests)+1)*100)
	
	// Print detailed results for failed tests
	fmt.Printf("\n=== Failed Tests Details ===\n")
	for _, result := range results {
		if !result.Passed {
			fmt.Printf("❌ %s: %s\n", result.Test.Name, result.Message)
		}
	}
	
	if passed == len(tests)+1 {
		fmt.Printf("\n🎉 All security tests passed!\n")
	} else {
		fmt.Printf("\n⚠️  Some security tests failed. Please review the implementation.\n")
	}
}

func runSecurityTest(test SecurityTest) SecurityTestResult {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// Prepare request body
	var bodyReader io.Reader
	if test.Body != nil {
		if bodyBytes, err := json.Marshal(test.Body); err == nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
	}
	
	// Create request
	req, err := http.NewRequest(test.Method, test.URL, bodyReader)
	if err != nil {
		return SecurityTestResult{
			Test:    test,
			Passed:  false,
			Error:   err,
			Message: "Failed to create request: " + err.Error(),
		}
	}
	
	// Set headers
	if test.Headers != nil {
		for key, value := range test.Headers {
			if value == "" {
				// Remove header if value is empty
				req.Header.Del(key)
			} else {
				req.Header.Set(key, value)
			}
		}
	}
	
	// Set default User-Agent if not specified and not intentionally empty
	if req.Header.Get("User-Agent") == "" && (test.Headers == nil || test.Headers["User-Agent"] != "") {
		req.Header.Set("User-Agent", "SecurityTest/1.0")
	}
	
	// Make request
	resp, err := client.Do(req)
	if err != nil {
		return SecurityTestResult{
			Test:    test,
			Passed:  false,
			Error:   err,
			Message: "Request failed: " + err.Error(),
		}
	}
	defer resp.Body.Close()
	
	// Check response
	passed := resp.StatusCode == test.ExpectedCode
	message := fmt.Sprintf("Expected %d, got %d", test.ExpectedCode, resp.StatusCode)
	
	// Additional checks for security headers test
	if test.Name == "Security Headers Check" && resp.StatusCode == 200 {
		securityHeaders := []string{
			"X-Content-Type-Options",
			"X-Frame-Options", 
			"X-XSS-Protection",
			"Content-Security-Policy",
			"Referrer-Policy",
		}
		
		missingHeaders := []string{}
		for _, header := range securityHeaders {
			if resp.Header.Get(header) == "" {
				missingHeaders = append(missingHeaders, header)
			}
		}
		
		if len(missingHeaders) > 0 {
			passed = false
			message = "Missing security headers: " + strings.Join(missingHeaders, ", ")
		} else {
			message = "All security headers present"
		}
	}
	
	return SecurityTestResult{
		Test:     test,
		Passed:   passed,
		Response: resp,
		Message:  message,
	}
}

func testRateLimiting(baseURL string) bool {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	
	// Make multiple rapid requests to trigger rate limiting
	rateLimitTriggered := false
	
	for i := 0; i < 15; i++ { // More than the auth rate limit
		body := map[string]string{
			"email":    "test@example.com",
			"password": "wrongpassword",
		}
		
		bodyBytes, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", baseURL+"/auth/login", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "SecurityTest/1.0")
		
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
		
		if resp.StatusCode == 429 {
			rateLimitTriggered = true
			fmt.Printf("Rate limit triggered after %d requests\n", i+1)
			break
		}
		
		// Small delay between requests
		time.Sleep(50 * time.Millisecond)
	}
	
	return rateLimitTriggered
}