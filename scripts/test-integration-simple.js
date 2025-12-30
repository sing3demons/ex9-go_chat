#!/usr/bin/env node

/**
 * Simple Integration Test
 * Tests core functionality without hitting rate limits
 */

const http = require('http');
const WebSocket = require('ws');

const API_URL = 'http://localhost:8080';
const WS_URL = 'ws://localhost:8080/ws/connect';

class SimpleIntegrationTest {
  constructor() {
    this.user = null;
    this.room = null;
    this.ws = null;
  }

  async runTest() {
    console.log('🚀 Running Simple Integration Test\n');
    
    try {
      console.log('1. Testing Backend Health...');
      await this.testHealth();
      console.log('✅ Backend is healthy\n');
      
      console.log('2. Testing User Registration...');
      await this.testRegistration();
      console.log('✅ User registration successful\n');
      
      console.log('3. Testing User Login...');
      await this.testLogin();
      console.log('✅ User login successful\n');
      
      console.log('4. Testing WebSocket Connection...');
      await this.testWebSocket();
      console.log('✅ WebSocket connection successful\n');
      
      console.log('5. Testing Room Creation...');
      await this.testRoomCreation();
      console.log('✅ Room creation successful\n');
      
      console.log('6. Testing Real-time Messaging...');
      await this.testMessaging();
      console.log('✅ Real-time messaging successful\n');
      
      console.log('7. Testing Message History...');
      await this.testMessageHistory();
      console.log('✅ Message history retrieval successful\n');
      
      console.log('🎉 ALL TESTS PASSED! The chat application is working correctly.\n');
      
      console.log('📊 Integration Test Summary:');
      console.log('   ✅ Backend Health Check');
      console.log('   ✅ User Registration & Authentication');
      console.log('   ✅ WebSocket Real-time Communication');
      console.log('   ✅ Room Management');
      console.log('   ✅ Message Broadcasting');
      console.log('   ✅ Message History & Persistence');
      console.log('   ✅ End-to-End User Flow');
      
    } catch (error) {
      console.error('❌ Integration test failed:', error.message);
      process.exit(1);
    } finally {
      await this.cleanup();
    }
  }

  async testHealth() {
    const response = await this.httpRequest('GET', '/health');
    if (response.status !== 'ok') {
      throw new Error('Backend health check failed');
    }
  }

  async testRegistration() {
    const userData = {
      username: `testuser_${Date.now()}`,
      email: `test_${Date.now()}@example.com`,
      password: 'testpass123'
    };
    
    const response = await this.httpRequest('POST', '/auth/register', userData);
    if (!response.user) {
      throw new Error('User registration failed');
    }
    
    this.user = { ...userData, id: response.user.id };
  }

  async testLogin() {
    const loginData = { email: this.user.email, password: this.user.password };
    const response = await this.httpRequest('POST', '/auth/login', loginData);
    
    if (!response.user || !response.access_token) {
      throw new Error('User login failed');
    }
    
    this.user.token = response.access_token;
    
    // Test profile access
    const profile = await this.httpRequest('GET', '/auth/profile', null, this.user.token);
    if (profile.user.id !== this.user.id) {
      throw new Error('Profile access failed');
    }
  }

  async testWebSocket() {
    console.log('Attempting WebSocket connection to:', WS_URL);
    console.log('Using token:', this.user.token.substring(0, 50) + '...');
    
    this.ws = await this.createWebSocketConnection(this.user.token);
    
    // Test basic WebSocket communication
    console.log('WebSocket connected, sending test message...');
    await this.sendWebSocketMessage('get_user_rooms', {});
    const response = await this.waitForWebSocketMessage('user_rooms', 3000);
    
    if (!Array.isArray(response.rooms)) {
      throw new Error('WebSocket communication failed');
    }
    
    console.log('WebSocket communication successful, received rooms:', response.rooms.length);
  }

  async testRoomCreation() {
    const roomData = { name: `TestRoom_${Date.now()}`, description: 'Integration Test Room' };
    
    // Create room via HTTP API
    const response = await this.httpRequest('POST', '/rooms', roomData, this.user.token);
    if (!response.id || !response.name) {
      throw new Error('Room creation via API failed');
    }
    
    this.room = response;
    
    // Verify room creation via WebSocket
    await this.sendWebSocketMessage('get_user_rooms', {});
    const roomsResponse = await this.waitForWebSocketMessage('user_rooms', 3000);
    
    const createdRoom = roomsResponse.rooms.find(r => r.id === this.room.id);
    if (!createdRoom) {
      throw new Error('Room not found in user rooms after creation');
    }
  }

  async testMessaging() {
    // Join the room for messaging
    await this.sendWebSocketMessage('join_room', { room_id: this.room.id });
    await this.sleep(500); // Wait for room joining to complete
    
    const testMessage = 'Hello from integration test!';
    
    // Send message
    await this.sendWebSocketMessage('send_message', {
      room_id: this.room.id,
      content: testMessage
    });
    
    // We should receive our own message back
    const receivedMessage = await this.waitForWebSocketMessage('room_message', 3000);
    
    if (receivedMessage.content !== testMessage) {
      throw new Error(`Message content mismatch: expected "${testMessage}", got "${receivedMessage.content}"`);
    }
    
    if (receivedMessage.room_id !== this.room.id) {
      throw new Error('Message received in wrong room');
    }
  }

  async testMessageHistory() {
    // Get message history via HTTP API
    const historyResponse = await this.httpRequest('GET', `/rooms/${this.room.id}/messages/recent?limit=10`, null, this.user.token);
    
    if (!Array.isArray(historyResponse) || historyResponse.length === 0) {
      throw new Error('Message history retrieval failed');
    }
    
    // Verify our test message is in the history
    const testMessageFound = historyResponse.some(m => m.content === 'Hello from integration test!');
    if (!testMessageFound) {
      throw new Error('Test message not found in history');
    }
    
    // Test WebSocket history retrieval
    await this.sendWebSocketMessage('get_room_history', {
      room_id: this.room.id,
      limit: 10
    });
    
    const wsHistory = await this.waitForWebSocketMessage('room_history', 3000);
    if (!Array.isArray(wsHistory.messages) || wsHistory.messages.length === 0) {
      throw new Error('WebSocket message history retrieval failed');
    }
  }

  // Helper methods
  async httpRequest(method, path, data = null, token = null) {
    return new Promise((resolve, reject) => {
      const options = {
        hostname: 'localhost',
        port: 8080,
        path,
        method,
        headers: {
          'Content-Type': 'application/json',
          ...(token && { 'Authorization': `Bearer ${token}` })
        }
      };

      const makeRequest = (requestOptions) => {
        const req = http.request(requestOptions, (res) => {
          // Handle redirects
          if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
            const redirectUrl = new URL(res.headers.location, `http://${requestOptions.hostname}:${requestOptions.port}`);
            const redirectOptions = {
              ...requestOptions,
              path: redirectUrl.pathname + redirectUrl.search
            };
            return makeRequest(redirectOptions);
          }

          let responseData = '';
          res.on('data', chunk => responseData += chunk);
          res.on('end', () => {
            try {
              const parsed = JSON.parse(responseData);
              if (res.statusCode >= 400) {
                reject(new Error(parsed.error || `HTTP ${res.statusCode}`));
              } else {
                resolve(parsed);
              }
            } catch (error) {
              reject(new Error(`Failed to parse response: ${responseData}`));
            }
          });
        });

        req.on('error', reject);
        req.setTimeout(5000, () => reject(new Error('Request timeout')));

        if (data) {
          req.write(JSON.stringify(data));
        }
        req.end();
      };

      makeRequest(options);
    });
  }

  async createWebSocketConnection(token) {
    return new Promise((resolve, reject) => {
      const ws = new WebSocket(`${WS_URL}?token=${encodeURIComponent(token)}`);
      
      const timeout = setTimeout(() => {
        console.log('WebSocket connection timeout - closing connection');
        ws.close();
        reject(new Error('WebSocket connection timeout'));
      }, 3000); // Reduced timeout to 3 seconds

      ws.on('open', () => {
        console.log('WebSocket connection opened successfully');
        clearTimeout(timeout);
        resolve(ws);
      });

      ws.on('error', (error) => {
        console.log('WebSocket connection error:', error.message);
        clearTimeout(timeout);
        reject(error);
      });

      ws.on('close', (code, reason) => {
        console.log('WebSocket closed during connection:', code, reason.toString());
        clearTimeout(timeout);
        if (code !== 1000) {
          reject(new Error(`WebSocket closed with code ${code}: ${reason}`));
        }
      });
    });
  }

  async sendWebSocketMessage(type, data) {
    const message = {
      type,
      data,
      timestamp: new Date()
    };
    console.log('📤 Sending WebSocket message:', type, JSON.stringify(data));
    this.ws.send(JSON.stringify(message));
  }

  async waitForWebSocketMessage(expectedType, timeout = 3000) {
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        reject(new Error(`Timeout waiting for WebSocket message: ${expectedType}`));
      }, timeout);

      const messageHandler = (data) => {
        try {
          const message = JSON.parse(data.toString());
          console.log('📨 Received WebSocket message:', message.type, JSON.stringify(message.data).substring(0, 100));
          if (message.type === expectedType) {
            clearTimeout(timer);
            this.ws.removeListener('message', messageHandler);
            resolve(message.data);
          }
        } catch (error) {
          console.log('📨 Received raw WebSocket message:', data.toString().substring(0, 100));
          // Ignore parsing errors, continue waiting
        }
      };

      this.ws.on('message', messageHandler);
    });
  }

  async sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
  }

  async cleanup() {
    console.log('🧹 Cleaning up...');
    
    if (this.ws) {
      this.ws.close();
    }
    
    // Clean up test room (optional)
    if (this.room && this.user) {
      try {
        await this.httpRequest('DELETE', `/rooms/${this.room.id}`, null, this.user.token);
        console.log('✅ Test room cleaned up');
      } catch (error) {
        console.log('ℹ️  Could not delete test room (this is okay)');
      }
    }
  }
}

// Check if WebSocket module is available
try {
  require('ws');
} catch (error) {
  console.log('⚠️  WebSocket module not found. Please run: npm install ws');
  process.exit(1);
}

// Run the test
const tester = new SimpleIntegrationTest();
tester.runTest().catch(console.error);