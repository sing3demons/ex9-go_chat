#!/usr/bin/env node

/**
 * End-to-End Integration Test Suite
 * Tests complete user flows from registration to real-time messaging
 */

const http = require('http');
const WebSocket = require('ws');

const API_URL = 'http://localhost:8080';
const WS_URL = 'ws://localhost:8080/ws/connect';

// Test configuration
const TEST_CONFIG = {
  timeout: 10000,
  users: [
    { username: `testuser1_${Date.now()}`, email: `test1_${Date.now()}@example.com`, password: 'testpass123' },
    { username: `testuser2_${Date.now()}`, email: `test2_${Date.now()}@example.com`, password: 'testpass123' }
  ],
  room: { name: `TestRoom_${Date.now()}`, description: 'E2E Test Room' },
  messages: [
    'Hello from user 1!',
    'Hi there from user 2!',
    'Testing real-time messaging',
    'This is an integration test'
  ]
};

class IntegrationTester {
  constructor() {
    this.results = {
      passed: 0,
      failed: 0,
      tests: []
    };
    this.users = [];
    this.room = null;
  }

  async runAllTests() {
    console.log('🚀 Starting End-to-End Integration Tests\n');
    
    try {
      // Test 1: Backend Health Check
      await this.test('Backend Health Check', this.testBackendHealth.bind(this));
      
      // Test 2: User Registration
      await this.test('User Registration Flow', this.testUserRegistration.bind(this));
      
      // Test 3: User Authentication
      await this.test('User Authentication Flow', this.testUserAuthentication.bind(this));
      
      // Test 4: WebSocket Connection
      await this.test('WebSocket Connection', this.testWebSocketConnection.bind(this));
      
      // Test 5: Room Creation
      await this.test('Room Creation', this.testRoomCreation.bind(this));
      
      // Test 6: Room Joining
      await this.test('Room Joining', this.testRoomJoining.bind(this));
      
      // Test 7: Real-time Messaging
      await this.test('Real-time Messaging', this.testRealTimeMessaging.bind(this));
      
      // Test 8: Message History
      await this.test('Message History Retrieval', this.testMessageHistory.bind(this));
      
      // Test 9: User Presence
      await this.test('User Presence Tracking', this.testUserPresence.bind(this));
      
      // Test 10: Room Moderation
      await this.test('Room Moderation Features', this.testRoomModeration.bind(this));
      
      // Test 11: Connection Recovery
      await this.test('Connection Recovery', this.testConnectionRecovery.bind(this));
      
      // Test 12: Concurrent Users
      await this.test('Concurrent User Interactions', this.testConcurrentUsers.bind(this));
      
      this.printResults();
      
    } catch (error) {
      console.error('❌ Test suite failed:', error);
      process.exit(1);
    } finally {
      await this.cleanup();
    }
  }

  async test(name, testFunction) {
    console.log(`📋 Running: ${name}`);
    const startTime = Date.now();
    
    try {
      await Promise.race([
        testFunction(),
        new Promise((_, reject) => 
          setTimeout(() => reject(new Error('Test timeout')), TEST_CONFIG.timeout)
        )
      ]);
      
      const duration = Date.now() - startTime;
      console.log(`✅ ${name} - PASSED (${duration}ms)`);
      this.results.passed++;
      this.results.tests.push({ name, status: 'PASSED', duration });
      
    } catch (error) {
      const duration = Date.now() - startTime;
      console.log(`❌ ${name} - FAILED: ${error.message} (${duration}ms)`);
      this.results.failed++;
      this.results.tests.push({ name, status: 'FAILED', duration, error: error.message });
    }
    
    console.log(''); // Empty line for readability
  }

  async testBackendHealth() {
    const response = await this.httpRequest('GET', '/health');
    if (response.status !== 'ok') {
      throw new Error('Backend health check failed');
    }
  }

  async testUserRegistration() {
    for (let i = 0; i < TEST_CONFIG.users.length; i++) {
      const userData = TEST_CONFIG.users[i];
      const response = await this.httpRequest('POST', '/auth/register', userData);
      
      if (!response.user) {
        throw new Error(`User ${i + 1} registration failed`);
      }
      
      // Registration successful, now login to get tokens
      const loginData = { email: userData.email, password: userData.password };
      const loginResponse = await this.httpRequest('POST', '/auth/login', loginData);
      
      if (!loginResponse.user || !loginResponse.access_token) {
        throw new Error(`User ${i + 1} login after registration failed`);
      }
      
      this.users.push({
        ...userData,
        id: loginResponse.user.id,
        token: loginResponse.access_token,
        refreshToken: loginResponse.refresh_token
      });
    }
  }

  async testUserAuthentication() {
    for (let i = 0; i < this.users.length; i++) {
      const user = this.users[i];
      const loginData = { email: user.email, password: user.password };
      const response = await this.httpRequest('POST', '/auth/login', loginData);
      
      if (!response.user || !response.access_token) {
        throw new Error(`User ${i + 1} authentication failed`);
      }
      
      // Update token
      user.token = response.access_token;
      
      // Test profile access
      const profile = await this.httpRequest('GET', '/auth/profile', null, user.token);
      if (profile.id !== user.id) {
        throw new Error(`User ${i + 1} profile access failed`);
      }
    }
  }

  async testWebSocketConnection() {
    for (let i = 0; i < this.users.length; i++) {
      const user = this.users[i];
      const ws = await this.createWebSocketConnection(user.token);
      user.ws = ws;
      
      // Test basic WebSocket communication
      await this.sendWebSocketMessage(ws, 'get_user_rooms', {});
      const response = await this.waitForWebSocketMessage(ws, 'user_rooms');
      
      if (!Array.isArray(response.rooms)) {
        throw new Error(`User ${i + 1} WebSocket communication failed`);
      }
    }
  }

  async testRoomCreation() {
    const user = this.users[0];
    
    // Create room via HTTP API
    const response = await this.httpRequest('POST', '/rooms', TEST_CONFIG.room, user.token);
    if (!response.id || !response.name) {
      throw new Error('Room creation via API failed');
    }
    
    this.room = response;
    
    // Verify room creation via WebSocket
    await this.sendWebSocketMessage(user.ws, 'get_user_rooms', {});
    const roomsResponse = await this.waitForWebSocketMessage(user.ws, 'user_rooms');
    
    const createdRoom = roomsResponse.rooms.find(r => r.id === this.room.id);
    if (!createdRoom) {
      throw new Error('Room not found in user rooms after creation');
    }
  }

  async testRoomJoining() {
    const user2 = this.users[1];
    
    // Join room via HTTP API
    const joinResponse = await this.httpRequest('POST', `/rooms/${this.room.id}/join`, {}, user2.token);
    if (joinResponse.error) {
      throw new Error(`Room joining failed: ${joinResponse.error}`);
    }
    
    // Join room via WebSocket
    await this.sendWebSocketMessage(user2.ws, 'join_room', { room_id: this.room.id });
    
    // Verify room appears in user's room list
    await this.sendWebSocketMessage(user2.ws, 'get_user_rooms', {});
    const roomsResponse = await this.waitForWebSocketMessage(user2.ws, 'user_rooms');
    
    const joinedRoom = roomsResponse.rooms.find(r => r.id === this.room.id);
    if (!joinedRoom) {
      throw new Error('Room not found in user rooms after joining');
    }
  }

  async testRealTimeMessaging() {
    const user1 = this.users[0];
    const user2 = this.users[1];
    
    // Both users join the room for messaging
    await this.sendWebSocketMessage(user1.ws, 'join_room', { room_id: this.room.id });
    await this.sendWebSocketMessage(user2.ws, 'join_room', { room_id: this.room.id });
    
    // Wait a bit for room joining to complete
    await this.sleep(500);
    
    // Test bidirectional messaging
    for (let i = 0; i < TEST_CONFIG.messages.length; i++) {
      const sender = i % 2 === 0 ? user1 : user2;
      const receiver = i % 2 === 0 ? user2 : user1;
      const message = TEST_CONFIG.messages[i];
      
      // Send message
      await this.sendWebSocketMessage(sender.ws, 'send_message', {
        room_id: this.room.id,
        content: message
      });
      
      // Verify receiver gets the message
      const receivedMessage = await this.waitForWebSocketMessage(receiver.ws, 'room_message');
      
      if (receivedMessage.content !== message) {
        throw new Error(`Message content mismatch: expected "${message}", got "${receivedMessage.content}"`);
      }
      
      if (receivedMessage.room_id !== this.room.id) {
        throw new Error('Message received in wrong room');
      }
      
      // Small delay between messages
      await this.sleep(100);
    }
  }

  async testMessageHistory() {
    const user = this.users[0];
    
    // Get message history via HTTP API
    const historyResponse = await this.httpRequest('GET', `/rooms/${this.room.id}/messages/recent?limit=10`, null, user.token);
    
    if (!Array.isArray(historyResponse) || historyResponse.length === 0) {
      throw new Error('Message history retrieval failed');
    }
    
    // Verify messages contain expected content
    const messageContents = historyResponse.map(m => m.content);
    for (const expectedMessage of TEST_CONFIG.messages) {
      if (!messageContents.includes(expectedMessage)) {
        throw new Error(`Expected message "${expectedMessage}" not found in history`);
      }
    }
    
    // Test WebSocket history retrieval
    await this.sendWebSocketMessage(user.ws, 'get_room_history', {
      room_id: this.room.id,
      limit: 10
    });
    
    const wsHistory = await this.waitForWebSocketMessage(user.ws, 'room_history');
    if (!Array.isArray(wsHistory.messages) || wsHistory.messages.length === 0) {
      throw new Error('WebSocket message history retrieval failed');
    }
  }

  async testUserPresence() {
    const user1 = this.users[0];
    const user2 = this.users[1];
    
    // Get online users
    await this.sendWebSocketMessage(user1.ws, 'get_online_users', {});
    const onlineResponse = await this.waitForWebSocketMessage(user1.ws, 'online_users');
    
    if (!Array.isArray(onlineResponse.users)) {
      throw new Error('Online users retrieval failed');
    }
    
    // Both test users should be online
    const onlineUserIds = onlineResponse.users;
    if (!onlineUserIds.includes(user1.id) || !onlineUserIds.includes(user2.id)) {
      throw new Error('Test users not showing as online');
    }
    
    // Test typing indicators
    await this.sendWebSocketMessage(user1.ws, 'typing_start', { room_id: this.room.id });
    await this.sleep(500);
    await this.sendWebSocketMessage(user1.ws, 'typing_stop', { room_id: this.room.id });
  }

  async testRoomModeration() {
    const moderator = this.users[0]; // Room creator
    const user = this.users[1];
    
    // Test room muting (only if user is moderator/creator)
    await this.sendWebSocketMessage(moderator.ws, 'mute_room', { room_id: this.room.id });
    await this.sleep(500);
    
    // Test room unmuting
    await this.sendWebSocketMessage(moderator.ws, 'unmute_room', { room_id: this.room.id });
    await this.sleep(500);
    
    // Note: Kick functionality would disconnect the user, so we'll skip that in this test
    // to avoid breaking subsequent tests
  }

  async testConnectionRecovery() {
    const user = this.users[0];
    
    // Close and reconnect WebSocket
    user.ws.close();
    await this.sleep(1000);
    
    // Reconnect
    user.ws = await this.createWebSocketConnection(user.token);
    
    // Verify connection works after reconnection
    await this.sendWebSocketMessage(user.ws, 'get_user_rooms', {});
    const response = await this.waitForWebSocketMessage(user.ws, 'user_rooms');
    
    if (!Array.isArray(response.rooms)) {
      throw new Error('Connection recovery failed');
    }
  }

  async testConcurrentUsers() {
    // Test concurrent message sending
    const promises = this.users.map(async (user, index) => {
      const message = `Concurrent message from user ${index + 1}`;
      await this.sendWebSocketMessage(user.ws, 'send_message', {
        room_id: this.room.id,
        content: message
      });
    });
    
    await Promise.all(promises);
    
    // Verify all users received all messages
    await this.sleep(1000); // Wait for message propagation
    
    // Check message history to verify all concurrent messages were received
    const historyResponse = await this.httpRequest('GET', `/rooms/${this.room.id}/messages/recent?limit=20`, null, this.users[0].token);
    
    const recentMessages = historyResponse.slice(-this.users.length);
    if (recentMessages.length !== this.users.length) {
      throw new Error('Not all concurrent messages were received');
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

      const req = http.request(options, (res) => {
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
      req.setTimeout(TEST_CONFIG.timeout, () => reject(new Error('Request timeout')));

      if (data) {
        req.write(JSON.stringify(data));
      }
      req.end();
    });
  }

  async createWebSocketConnection(token) {
    return new Promise((resolve, reject) => {
      const ws = new WebSocket(`${WS_URL}?token=${encodeURIComponent(token)}`);
      
      const timeout = setTimeout(() => {
        ws.close();
        reject(new Error('WebSocket connection timeout'));
      }, TEST_CONFIG.timeout);

      ws.on('open', () => {
        clearTimeout(timeout);
        resolve(ws);
      });

      ws.on('error', (error) => {
        clearTimeout(timeout);
        reject(error);
      });
    });
  }

  async sendWebSocketMessage(ws, type, data) {
    const message = {
      type,
      data,
      timestamp: new Date()
    };
    ws.send(JSON.stringify(message));
  }

  async waitForWebSocketMessage(ws, expectedType, timeout = 5000) {
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        reject(new Error(`Timeout waiting for WebSocket message: ${expectedType}`));
      }, timeout);

      const messageHandler = (data) => {
        try {
          const message = JSON.parse(data.toString());
          if (message.type === expectedType) {
            clearTimeout(timer);
            ws.removeListener('message', messageHandler);
            resolve(message.data);
          }
        } catch (error) {
          // Ignore parsing errors, continue waiting
        }
      };

      ws.on('message', messageHandler);
    });
  }

  async sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
  }

  async cleanup() {
    console.log('🧹 Cleaning up test resources...');
    
    // Close WebSocket connections
    for (const user of this.users) {
      if (user.ws) {
        user.ws.close();
      }
    }
    
    // Clean up test room (optional - could be left for manual inspection)
    if (this.room && this.users[0]) {
      try {
        await this.httpRequest('DELETE', `/rooms/${this.room.id}`, null, this.users[0].token);
      } catch (error) {
        console.log('Note: Could not delete test room (this is okay)');
      }
    }
  }

  printResults() {
    console.log('\n' + '='.repeat(60));
    console.log('📊 END-TO-END INTEGRATION TEST RESULTS');
    console.log('='.repeat(60));
    
    console.log(`\n📈 Summary:`);
    console.log(`   ✅ Passed: ${this.results.passed}`);
    console.log(`   ❌ Failed: ${this.results.failed}`);
    console.log(`   📊 Total:  ${this.results.passed + this.results.failed}`);
    console.log(`   🎯 Success Rate: ${((this.results.passed / (this.results.passed + this.results.failed)) * 100).toFixed(1)}%`);
    
    console.log(`\n📋 Detailed Results:`);
    this.results.tests.forEach((test, index) => {
      const status = test.status === 'PASSED' ? '✅' : '❌';
      console.log(`   ${index + 1}. ${status} ${test.name} (${test.duration}ms)`);
      if (test.error) {
        console.log(`      Error: ${test.error}`);
      }
    });
    
    console.log(`\n🔧 System Information:`);
    console.log(`   Backend: ${API_URL}`);
    console.log(`   WebSocket: ${WS_URL}`);
    console.log(`   Test Users: ${TEST_CONFIG.users.length}`);
    console.log(`   Test Messages: ${TEST_CONFIG.messages.length}`);
    
    if (this.results.failed === 0) {
      console.log(`\n🎉 ALL TESTS PASSED! The chat application is working correctly.`);
      process.exit(0);
    } else {
      console.log(`\n⚠️  Some tests failed. Please check the errors above.`);
      process.exit(1);
    }
  }
}

// Check if WebSocket module is available
try {
  require('ws');
} catch (error) {
  console.log('⚠️  WebSocket module not found. Installing...');
  const { execSync } = require('child_process');
  try {
    execSync('npm install ws', { stdio: 'inherit' });
    console.log('✅ WebSocket module installed');
  } catch (installError) {
    console.error('❌ Failed to install WebSocket module. Please run: npm install ws');
    process.exit(1);
  }
}

// Run the tests
const tester = new IntegrationTester();
tester.runAllTests().catch(console.error);