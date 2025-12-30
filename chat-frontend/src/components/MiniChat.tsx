import React, { useState, useEffect, useRef } from 'react';
import './MiniChat.css';

interface Message {
  id: string;
  content: string;
  sender_id: string;
  username: string;
  created_at: string;
  message_type: string;
}

interface Room {
  id: string;
  name: string;
  description: string;
  participant_count: number;
  is_muted: boolean;
  can_moderate: boolean;
}

interface User {
  id: string;
  username: string;
  email: string;
}

const MiniChat: React.FC = () => {
  const [ws, setWs] = useState<WebSocket | null>(null);
  const [connected, setConnected] = useState(false);
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string>('');
  
  // Auth states
  const [showAuth, setShowAuth] = useState(true);
  const [isLogin, setIsLogin] = useState(true);
  const [email, setEmail] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  
  // Chat states
  const [rooms, setRooms] = useState<Room[]>([]);
  const [currentRoom, setCurrentRoom] = useState<Room | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [newMessage, setNewMessage] = useState('');
  const [onlineUsers, setOnlineUsers] = useState<string[]>([]);
  const [typingUsers, setTypingUsers] = useState<Set<string>>(new Set());
  
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const typingTimeoutRef = useRef<NodeJS.Timeout | null>(null);

  // Auto scroll to bottom
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  // Authentication
  const handleAuth = async (e: React.FormEvent) => {
    e.preventDefault();
    
    try {
      const endpoint = isLogin ? '/auth/login' : '/auth/register';
      const body = isLogin 
        ? { email, password }
        : { username, email, password };

      const response = await fetch(`http://localhost:8080${endpoint}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
      });

      const data = await response.json();
      
      if (response.ok) {
        if (isLogin) {
          setToken(data.access_token);
          setUser(data.user);
          setShowAuth(false);
          connectWebSocket(data.access_token);
        } else {
          // After registration, switch to login
          setIsLogin(true);
          alert('Registration successful! Please login.');
        }
      } else {
        alert(data.error || 'Authentication failed');
      }
    } catch (error) {
      alert('Network error');
    }
  };

  // WebSocket connection
  const connectWebSocket = (authToken: string) => {
    const websocket = new WebSocket(`ws://localhost:8080/ws/connect?token=${encodeURIComponent(authToken)}`);
    
    websocket.onopen = () => {
      console.log('Connected to chat server');
      setConnected(true);
      setWs(websocket);
      
      // Get user rooms
      websocket.send(JSON.stringify({
        type: 'get_user_rooms',
        data: {}
      }));
      
      // Get online users
      websocket.send(JSON.stringify({
        type: 'get_online_users',
        data: {}
      }));
    };

    websocket.onmessage = (event) => {
      const message = JSON.parse(event.data);
      handleWebSocketMessage(message);
    };

    websocket.onclose = () => {
      console.log('Disconnected from chat server');
      setConnected(false);
      setWs(null);
    };

    websocket.onerror = (error) => {
      console.error('WebSocket error:', error);
      setConnected(false);
    };
  };

  // Handle WebSocket messages
  const handleWebSocketMessage = (message: any) => {
    switch (message.type) {
      case 'connection':
        console.log('Welcome message:', message.data);
        break;
        
      case 'user_rooms':
        setRooms(message.data.rooms || []);
        break;
        
      case 'online_users':
        setOnlineUsers(message.data.users || []);
        break;
        
      case 'room_joined':
        setCurrentRoom({
          id: message.data.room_id,
          name: message.data.room_name,
          description: message.data.room_description,
          participant_count: message.data.participant_count,
          is_muted: message.data.is_muted,
          can_moderate: message.data.can_moderate
        });
        // Get room history
        if (ws) {
          ws.send(JSON.stringify({
            type: 'get_room_history',
            data: { room_id: message.data.room_id, limit: 50 }
          }));
        }
        break;
        
      case 'room_history':
        setMessages(message.data.messages || []);
        break;
        
      case 'room_message':
        setMessages(prev => [...prev, {
          id: message.data.id,
          content: message.data.content,
          sender_id: message.data.sender_id,
          username: message.data.username,
          created_at: message.data.created_at,
          message_type: message.data.message_type
        }]);
        break;
        
      case 'system_message':
        setMessages(prev => [...prev, {
          id: Date.now().toString(),
          content: message.data.content,
          sender_id: 'system',
          username: 'System',
          created_at: new Date().toISOString(),
          message_type: 'system'
        }]);
        break;
        
      case 'typing_indicator':
        const { user_id, username: typingUsername, is_typing } = message.data;
        if (user_id !== user?.id) {
          setTypingUsers(prev => {
            const newSet = new Set(prev);
            if (is_typing) {
              newSet.add(typingUsername);
            } else {
              newSet.delete(typingUsername);
            }
            return newSet;
          });
        }
        break;
        
      case 'user_status':
        // Handle user online/offline status
        break;
        
      default:
        console.log('Unknown message type:', message.type);
    }
  };

  // Create or join room
  const createRoom = async () => {
    const roomName = prompt('Enter room name:');
    if (!roomName || !ws) return;

    ws.send(JSON.stringify({
      type: 'create_room',
      data: {
        name: roomName,
        description: `Room created by ${user?.username}`
      }
    }));
  };

  const joinRoom = (roomId: string) => {
    if (!ws) return;
    
    ws.send(JSON.stringify({
      type: 'join_room',
      data: { room_id: roomId }
    }));
  };

  const leaveRoom = () => {
    if (!ws || !currentRoom) return;
    
    ws.send(JSON.stringify({
      type: 'leave_room',
      data: { room_id: currentRoom.id }
    }));
    
    setCurrentRoom(null);
    setMessages([]);
  };

  // Send message
  const sendMessage = (e: React.FormEvent) => {
    e.preventDefault();
    if (!newMessage.trim() || !ws || !currentRoom) return;

    ws.send(JSON.stringify({
      type: 'send_message',
      data: {
        room_id: currentRoom.id,
        content: newMessage.trim()
      }
    }));

    setNewMessage('');
    stopTyping();
  };

  // Typing indicators
  const startTyping = () => {
    if (!ws || !currentRoom) return;
    
    ws.send(JSON.stringify({
      type: 'typing_start',
      data: { room_id: currentRoom.id }
    }));
  };

  const stopTyping = () => {
    if (!ws || !currentRoom) return;
    
    ws.send(JSON.stringify({
      type: 'typing_stop',
      data: { room_id: currentRoom.id }
    }));
  };

  const handleTyping = (e: React.ChangeEvent<HTMLInputElement>) => {
    setNewMessage(e.target.value);
    
    // Start typing indicator
    startTyping();
    
    // Clear existing timeout
    if (typingTimeoutRef.current) {
      clearTimeout(typingTimeoutRef.current);
    }
    
    // Stop typing after 2 seconds of inactivity
    typingTimeoutRef.current = setTimeout(() => {
      stopTyping();
    }, 2000);
  };

  // Format timestamp
  const formatTime = (timestamp: string) => {
    return new Date(timestamp).toLocaleTimeString('th-TH', {
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  // Auth UI
  if (showAuth) {
    return (
      <div className="mini-chat">
        <div className="auth-container">
          <h2>{isLogin ? 'เข้าสู่ระบบ' : 'สมัครสมาชิก'}</h2>
          <form onSubmit={handleAuth}>
            {!isLogin && (
              <input
                type="text"
                placeholder="ชื่อผู้ใช้"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                required
              />
            )}
            <input
              type="email"
              placeholder="อีเมล"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
            <input
              type="password"
              placeholder="รหัสผ่าน (ต้องมี A-Z, a-z, 0-9, !@#$)"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
            <button type="submit">
              {isLogin ? 'เข้าสู่ระบบ' : 'สมัครสมาชิก'}
            </button>
          </form>
          <p>
            {isLogin ? 'ยังไม่มีบัญชี?' : 'มีบัญชีแล้ว?'}
            <button 
              type="button" 
              onClick={() => setIsLogin(!isLogin)}
              className="link-button"
            >
              {isLogin ? 'สมัครสมาชิก' : 'เข้าสู่ระบบ'}
            </button>
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="mini-chat">
      <div className="chat-header">
        <h2>💬 Mini Chat</h2>
        <div className="user-info">
          <span className={`status ${connected ? 'online' : 'offline'}`}>
            {connected ? '🟢' : '🔴'}
          </span>
          <span>{user?.username}</span>
        </div>
      </div>

      <div className="chat-body">
        {/* Sidebar */}
        <div className="sidebar">
          <div className="rooms-section">
            <div className="section-header">
              <h3>ห้องแชท</h3>
              <button onClick={createRoom} className="create-btn">+</button>
            </div>
            <div className="rooms-list">
              {rooms.map(room => (
                <div
                  key={room.id}
                  className={`room-item ${currentRoom?.id === room.id ? 'active' : ''}`}
                  onClick={() => joinRoom(room.id)}
                >
                  <div className="room-name">{room.name}</div>
                  <div className="room-count">{room.participant_count} คน</div>
                </div>
              ))}
            </div>
          </div>

          <div className="online-users">
            <h4>ออนไลน์ ({onlineUsers.length})</h4>
            <div className="users-list">
              {onlineUsers.map(userId => (
                <div key={userId} className="user-item">
                  🟢 {userId}
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Chat Area */}
        <div className="chat-area">
          {currentRoom ? (
            <>
              <div className="room-header">
                <h3>{currentRoom.name}</h3>
                <button onClick={leaveRoom} className="leave-btn">ออกจากห้อง</button>
              </div>

              <div className="messages-container">
                {messages.map(message => (
                  <div
                    key={message.id}
                    className={`message ${message.sender_id === user?.id ? 'own' : ''} ${message.message_type === 'system' ? 'system' : ''}`}
                  >
                    {message.message_type !== 'system' && (
                      <div className="message-header">
                        <span className="username">{message.username}</span>
                        <span className="timestamp">{formatTime(message.created_at)}</span>
                      </div>
                    )}
                    <div className="message-content">{message.content}</div>
                  </div>
                ))}
                
                {/* Typing indicators */}
                {typingUsers.size > 0 && (
                  <div className="typing-indicator">
                    {Array.from(typingUsers).join(', ')} กำลังพิมพ์...
                  </div>
                )}
                
                <div ref={messagesEndRef} />
              </div>

              <form onSubmit={sendMessage} className="message-form">
                <input
                  type="text"
                  value={newMessage}
                  onChange={handleTyping}
                  placeholder="พิมพ์ข้อความ..."
                  disabled={currentRoom.is_muted && !currentRoom.can_moderate}
                />
                <button type="submit" disabled={!newMessage.trim()}>
                  ส่ง
                </button>
              </form>
            </>
          ) : (
            <div className="no-room">
              <h3>เลือกห้องแชทหรือสร้างห้องใหม่</h3>
              <p>คลิกที่ห้องในรายการด้านซ้าย หรือกดปุ่ม + เพื่อสร้างห้องใหม่</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default MiniChat;