#!/usr/bin/env node

const WebSocket = require('ws');

const token = 'eyJhbGciOiJSUzI1NiIsImtpZCI6ImtleS0xNzY3MDgyNTQzIiwidHlwIjoiSldUIn0.eyJ1c2VyX2lkIjoiNjk1Mzk3NmViMzM0OTljMDAxYzFlYWVjIiwidXNlcm5hbWUiOiJ0ZXN0dXNlcjEyMyIsImtpZCI6ImtleS0xNzY3MDgyNTQzIiwiaXNzIjoiY2hhdC1iYWNrZW5kIiwic3ViIjoiNjk1Mzk3NmViMzM0OTljMDAxYzFlYWVjIiwiZXhwIjoxNzY3MDg2OTc1LCJuYmYiOjE3NjcwODYwNzUsImlhdCI6MTc2NzA4NjA3NSwianRpIjoiNjk1Mzk3ZmJiMzM0OTljMDAxYzFlYWYyIn0.pgxy0wKBFJDc_cl5e4LMb6eezQNyLx-Y3CwZp5MdmKrd8GtYDoZY0-KuyIsRwv1UgkznMsL9Avhjb9D9HN7Jw3X60Nb41ckOSKC_rLd4XsYaM3k2P2mzyiH9RchL7eS7VsGFqYbedsmAYMSwOHxbE_aEJChQjNBXYZ1oK6BFppM5XuF5NzWQJg4GIVwltaPmPOIJxg5Xfr9zVZ_WQKYJWlhyTHsvgzJPU_QgYlAuG8OWwebciU_-SqO0JV_CWY0E0udk4KNBYZmB42lwek_QNXideY7hSa6spA5xgcLRRWX2_qxw_LPGIEmJ-vig1KTbLDa3isuvh1_v-beZShy2Zw';

console.log('Testing WebSocket connection...');
console.log('Token:', token.substring(0, 50) + '...');

const ws = new WebSocket(`ws://localhost:8080/ws/connect?token=${encodeURIComponent(token)}`);

ws.on('open', () => {
  console.log('✅ WebSocket connected successfully');
  
  // Send a test message
  const testMessage = {
    type: 'get_user_rooms',
    data: {},
    timestamp: new Date()
  };
  
  console.log('Sending test message:', testMessage.type);
  ws.send(JSON.stringify(testMessage));
});

ws.on('message', (data) => {
  try {
    const message = JSON.parse(data.toString());
    console.log('📨 Received message:', message.type, message.data);
  } catch (error) {
    console.log('📨 Received raw message:', data.toString());
  }
});

ws.on('error', (error) => {
  console.log('❌ WebSocket error:', error.message);
  console.log('Error details:', error);
});

ws.on('close', (code, reason) => {
  console.log('🔌 WebSocket closed:', code, reason.toString());
  process.exit(code === 1000 ? 0 : 1);
});

// Timeout after 10 seconds
setTimeout(() => {
  console.log('❌ WebSocket connection timeout');
  ws.close();
  process.exit(1);
}, 10000);