#!/usr/bin/env node

const WebSocket = require('ws');
const fetch = require('node-fetch');

async function testWebSocket() {
  try {
    console.log('🔐 Registering new test user...');
    
    // Create a unique user for this test
    const timestamp = Date.now();
    const testUser = {
      username: `testuser${timestamp}`,
      email: `test${timestamp}@example.com`,
      password: 'Password123!'
    };

    // Register user
    const registerResponse = await fetch('http://localhost:8080/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(testUser)
    });

    if (!registerResponse.ok) {
      const error = await registerResponse.text();
      console.log('❌ Registration failed:', error);
      return;
    }

    const registerData = await registerResponse.json();
    console.log('✅ User registered:', registerData.user.username);

    // Login to get token
    console.log('🔑 Logging in...');
    const loginResponse = await fetch('http://localhost:8080/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        email: testUser.email,
        password: testUser.password
      })
    });

    if (!loginResponse.ok) {
      const error = await loginResponse.text();
      console.log('❌ Login failed:', error);
      return;
    }

    const loginData = await loginResponse.json();
    const token = loginData.access_token;
    console.log('✅ Login successful, token received');

    // Test WebSocket connection
    console.log('🔌 Testing WebSocket connection...');
    const ws = new WebSocket(`ws://localhost:8080/ws/connect?token=${encodeURIComponent(token)}`);

    ws.on('open', () => {
      console.log('✅ WebSocket connected successfully');
      
      // Send a test message
      const testMessage = {
        type: 'get_user_rooms',
        data: {},
        timestamp: new Date()
      };
      
      console.log('📤 Sending test message:', testMessage.type);
      ws.send(JSON.stringify(testMessage));
    });

    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 Received message:', message.type);
        if (message.data) {
          console.log('   Data:', JSON.stringify(message.data, null, 2));
        }
        
        // Close connection after receiving response
        setTimeout(() => {
          console.log('✅ Test completed successfully');
          ws.close();
          process.exit(0);
        }, 1000);
      } catch (error) {
        console.log('📨 Received raw message:', data.toString());
      }
    });

    ws.on('error', (error) => {
      console.log('❌ WebSocket error:', error.message);
      console.log('Error details:', error);
      process.exit(1);
    });

    ws.on('close', (code, reason) => {
      console.log('🔌 WebSocket closed:', code, reason.toString());
      if (code !== 1000) {
        process.exit(1);
      }
    });

    // Timeout after 15 seconds
    setTimeout(() => {
      console.log('❌ WebSocket connection timeout');
      ws.close();
      process.exit(1);
    }, 15000);

  } catch (error) {
    console.log('❌ Test failed:', error.message);
    process.exit(1);
  }
}

// Check if node-fetch is available
try {
  require('node-fetch');
} catch (error) {
  console.log('❌ node-fetch is required. Install it with: npm install node-fetch');
  process.exit(1);
}

testWebSocket();