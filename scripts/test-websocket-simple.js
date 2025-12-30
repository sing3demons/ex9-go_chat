#!/usr/bin/env node

const WebSocket = require('ws');

// Use a simple test with a hardcoded token
const token = 'test-token';

console.log('Testing WebSocket connection with simple token...');

const ws = new WebSocket(`ws://localhost:8080/ws/connect?token=${encodeURIComponent(token)}`);

ws.on('open', () => {
  console.log('✅ WebSocket connected successfully');
  ws.close();
});

ws.on('message', (data) => {
  console.log('📨 Received message:', data.toString());
});

ws.on('error', (error) => {
  console.log('❌ WebSocket error:', error.message);
  console.log('Error details:', error);
});

ws.on('close', (code, reason) => {
  console.log('🔌 WebSocket closed:', code, reason.toString());
  process.exit(code === 1000 ? 0 : 1);
});

// Timeout after 5 seconds
setTimeout(() => {
  console.log('❌ WebSocket connection timeout');
  ws.close();
  process.exit(1);
}, 5000);