package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	// Make a raw HTTP request without Go's HTTP client to test User-Agent validation
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Printf("Error connecting: %v\n", err)
		return
	}
	defer conn.Close()
	
	// Send raw HTTP request without User-Agent header
	request := "GET /.well-known/jwks.json HTTP/1.1\r\n" +
		"Host: localhost:8080\r\n" +
		"Connection: close\r\n" +
		"\r\n"
	
	fmt.Println("Sending raw request:")
	fmt.Print(request)
	
	_, err = conn.Write([]byte(request))
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	
	// Read response
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	buffer := make([]byte, 4096)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}
	
	fmt.Println("\nResponse:")
	fmt.Print(string(buffer[:n]))
}