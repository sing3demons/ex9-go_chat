package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("=== Quick Security Test ===")
	
	baseURL := "http://localhost:8080"
	client := &http.Client{Timeout: 5 * time.Second}
	
	// Test 1: SQL Injection Protection on JWKS endpoint (public)
	fmt.Print("1. SQL Injection Protection: ")
	resp, err := client.Get(baseURL + "/.well-known/jwks.json?test=' OR 1=1 --")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == 400 {
			fmt.Println("✅ PASS")
		} else {
			fmt.Printf("❌ FAIL (got %d, expected 400)\n", resp.StatusCode)
		}
	} else {
		fmt.Printf("❌ ERROR: %v\n", err)
	}
	
	// Test 2: XSS Protection on JWKS endpoint (public)
	fmt.Print("2. XSS Protection: ")
	resp, err = client.Get(baseURL + "/.well-known/jwks.json?test=<script>alert('xss')</script>")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == 400 {
			fmt.Println("✅ PASS")
		} else {
			fmt.Printf("❌ FAIL (got %d, expected 400)\n", resp.StatusCode)
		}
	} else {
		fmt.Printf("❌ ERROR: %v\n", err)
	}
	
	// Test 3: User-Agent Requirement on JWKS endpoint
	fmt.Print("3. User-Agent Requirement: ")
	req, _ := http.NewRequest("GET", baseURL+"/.well-known/jwks.json", nil)
	req.Header.Set("User-Agent", "") // Explicitly set empty User-Agent
	resp, err = client.Do(req)
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == 400 {
			fmt.Println("✅ PASS")
		} else {
			fmt.Printf("❌ FAIL (got %d, expected 400)\n", resp.StatusCode)
		}
	} else {
		fmt.Printf("❌ ERROR: %v\n", err)
	}
	
	// Test 4: Weak Password Rejection
	fmt.Print("4. Weak Password Rejection: ")
	body := map[string]string{
		"username": "testuser123",
		"email":    "test123@example.com",
		"password": "123456", // Weak password
	}
	bodyBytes, _ := json.Marshal(body)
	req, _ = http.NewRequest("POST", baseURL+"/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "SecurityTest/1.0")
	resp, err = client.Do(req)
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == 400 {
			fmt.Println("✅ PASS")
		} else {
			fmt.Printf("❌ FAIL (got %d, expected 400)\n", resp.StatusCode)
		}
	} else {
		fmt.Printf("❌ ERROR: %v\n", err)
	}
	
	// Test 5: Security Headers
	fmt.Print("5. Security Headers: ")
	req, _ = http.NewRequest("GET", baseURL+"/health", nil)
	req.Header.Set("User-Agent", "SecurityTest/1.0")
	resp, err = client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		
		requiredHeaders := []string{
			"X-Content-Type-Options",
			"X-Frame-Options", 
			"X-XSS-Protection",
			"Content-Security-Policy",
		}
		
		allPresent := true
		missing := []string{}
		for _, header := range requiredHeaders {
			if resp.Header.Get(header) == "" {
				allPresent = false
				missing = append(missing, header)
			}
		}
		
		if allPresent {
			fmt.Println("✅ PASS")
		} else {
			fmt.Printf("❌ FAIL (missing: %v)\n", missing)
		}
	} else {
		fmt.Printf("❌ ERROR: %v\n", err)
	}
	
	// Test 6: Rate Limiting
	fmt.Print("6. Rate Limiting: ")
	rateLimitTriggered := false
	for i := 0; i < 10; i++ {
		body := map[string]string{
			"email":    "nonexistent@example.com",
			"password": "wrongpassword",
		}
		bodyBytes, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", baseURL+"/auth/login", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "SecurityTest/1.0")
		
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 429 {
				rateLimitTriggered = true
				fmt.Printf("✅ PASS (triggered after %d attempts)\n", i+1)
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	if !rateLimitTriggered {
		fmt.Println("❌ FAIL (rate limit not triggered)")
	}
	
	fmt.Println("\n=== Security Test Complete ===")
}