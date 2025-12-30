package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Test what headers Go HTTP client sends by default
	req, _ := http.NewRequest("GET", "http://localhost:8080/.well-known/jwks.json", nil)
	
	fmt.Println("Default headers:")
	for name, values := range req.Header {
		for _, value := range values {
			fmt.Printf("%s: %s\n", name, value)
		}
	}
	
	fmt.Println("\nUser-Agent:", req.Header.Get("User-Agent"))
	fmt.Println("User-Agent empty?", req.Header.Get("User-Agent") == "")
	
	// Test setting empty User-Agent
	req.Header.Set("User-Agent", "")
	fmt.Println("After setting empty User-Agent:", req.Header.Get("User-Agent"))
	fmt.Println("User-Agent empty after set?", req.Header.Get("User-Agent") == "")
	
	// Test deleting User-Agent
	req.Header.Del("User-Agent")
	fmt.Println("After deleting User-Agent:", req.Header.Get("User-Agent"))
	fmt.Println("User-Agent empty after delete?", req.Header.Get("User-Agent") == "")
}