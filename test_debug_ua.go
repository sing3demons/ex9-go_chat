package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Test what User-Agent is actually being sent
	client := &http.Client{}
	
	// Test 1: Request with no User-Agent set
	fmt.Println("=== Test 1: No User-Agent set ===")
	req1, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	fmt.Printf("User-Agent before request: '%s'\n", req1.Header.Get("User-Agent"))
	
	resp1, err := client.Do(req1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response status: %d\n", resp1.StatusCode)
		resp1.Body.Close()
	}
	
	// Test 2: Request with empty User-Agent
	fmt.Println("\n=== Test 2: Empty User-Agent ===")
	req2, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	req2.Header.Set("User-Agent", "")
	fmt.Printf("User-Agent before request: '%s'\n", req2.Header.Get("User-Agent"))
	
	resp2, err := client.Do(req2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response status: %d\n", resp2.StatusCode)
		resp2.Body.Close()
	}
	
	// Test 3: Request with blocked User-Agent
	fmt.Println("\n=== Test 3: Blocked User-Agent ===")
	req3, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	req3.Header.Set("User-Agent", "curl/7.68.0")
	fmt.Printf("User-Agent before request: '%s'\n", req3.Header.Get("User-Agent"))
	
	resp3, err := client.Do(req3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response status: %d\n", resp3.StatusCode)
		resp3.Body.Close()
	}
}