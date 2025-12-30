package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Test if validation middleware is working by sending a request with a blocked user agent
	client := &http.Client{}

	req, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	req.Header.Set("User-Agent", "curl/7.68.0") // This should be blocked

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Response status: %d\n", resp.StatusCode)

	if resp.StatusCode == 403 {
		fmt.Println("✅ Blocked user agent validation is working")
	} else {
		fmt.Println("❌ Blocked user agent validation is NOT working")
	}

	// Test XSS in query parameter
	req2, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json?test=<script>alert('xss')</script>", nil)
	req2.Header.Set("User-Agent", "TestAgent/1.0")

	resp2, err := client.Do(req2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp2.Body.Close()

	fmt.Printf("XSS test response status: %d\n", resp2.StatusCode)

	if resp2.StatusCode == 400 {
		fmt.Println("✅ XSS validation is working")
	} else {
		fmt.Println("❌ XSS validation is NOT working")
	}

	// Test SQL injection in query parameter
	req3, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json?test=' OR 1=1 --", nil)
	req3.Header.Set("User-Agent", "TestAgent/1.0")

	resp3, err := client.Do(req3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp3.Body.Close()

	fmt.Printf("SQL injection test response status: %d\n", resp3.StatusCode)

	if resp3.StatusCode == 400 {
		fmt.Println("✅ SQL injection validation is working")
	} else {
		fmt.Println("❌ SQL injection validation is NOT working")
	}
}
