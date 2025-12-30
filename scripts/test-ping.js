#!/usr/bin/env node

const WebSocket = require('ws');
const http = require('http');

async function getToken() {
  return new Promise((resolve, reject) => {
    const data = JSON.stringify({
      email: 'test999@example.com',
      password: 'testpass123'
    });

    const options = {
      hostname: 'localhost',
      port: 8080,
      path: '/auth/login',
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Content-Length': data.length
      }
    };

    const req = http.request(options, (res) => {
      let responseData = '';
      res.on('data', chunk => responseData += chunk);
      res.on('end', () => {
        try {
          const parsed = JSON.parse(responseData);
          resolve(parsed.access_token);
        } catch (error) {
          reject(error);
        }
      });
    });

    req.on('error', reject);
    req.write(data);
    req.end();
  });
}

async function testPing() {
  try {
    const token = await getToken();
    console.log('Got token:', token.substring(0, 50) + '...');

    console.log('Testing WebSocket ping...');
    const ws = new WebSocket(`ws://localhost:8080/ws/connect?token=${encodeURIComponent(token)}`);

    ws.on('open', () => {
      console.log('✅ WebSocket connected!');
      
      // Send ping message
      const message = {
        type: 'ping',
        data: {},
        timestamp: new Date()
      };
      console.log('Sending ping message');
      ws.send(JSON.stringify(message));
      
      // Wait for response
      setTimeout(() => {
        console.log('No response received, closing connection');
        ws.close();
        process.exit(0);
      }, 2000);
    });

    ws.on('message', (data) => {
      console.log('📨 Received:', data.toString());
      ws.close();
      process.exit(0);
    });

    ws.on('error', (error) => {
      console.log('❌ Error:', error.message);
      process.exit(1);
    });

    setTimeout(() => {
      console.log('❌ Overall timeout');
      process.exit(1);
    }, 5000);

  } catch (error) {
    console.error('Failed to get token:', error);
    process.exit(1);
  }
}

testPing();