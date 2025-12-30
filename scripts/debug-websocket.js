#!/usr/bin/env node

const WebSocket = require('ws');
const http = require('http');

// Create a simple HTTP server to capture the request details
const server = http.createServer((req, res) => {
  console.log('=== HTTP Request Details ===');
  console.log('Method:', req.method);
  console.log('URL:', req.url);
  console.log('Headers:', JSON.stringify(req.headers, null, 2));
  console.log('HTTP Version:', req.httpVersion);
  
  res.writeHead(400, { 'Content-Type': 'text/plain' });
  res.end('Debug server');
});

server.listen(9999, () => {
  console.log('Debug server listening on port 9999');
  
  // Now make a WebSocket connection to our debug server
  console.log('\n=== Making WebSocket connection ===');
  const ws = new WebSocket('ws://localhost:9999/ws/connect?token=test-token');
  
  ws.on('error', (error) => {
    console.log('WebSocket error (expected):', error.message);
    server.close();
    process.exit(0);
  });
});