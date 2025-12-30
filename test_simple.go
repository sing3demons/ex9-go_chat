package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Test a simple request to see what happens
	client := &http.Client{}
	
	// Create request without User-Agent
	req, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	
	// Make sure no User-Agent is set
	req.Header.Del("User-Agent")
	
	fmt.Println("Request headers before sending:")
	for name, values := range req.Header {
		fmt.Printf("%s: %v\n", name, values)
	}
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	fmt.Printf("Response status: %d\n", resp.StatusCode)
	fmt.Printf("Response headers:\n")
	for name, values := range resp.Header {
		fmt.Printf("%s: %v\n", name, values)
	}
}