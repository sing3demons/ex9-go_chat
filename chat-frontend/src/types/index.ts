// User types
export interface User {
  id: string
  username: string
  email: string
  isOnline: boolean
  lastSeen: string
  createdAt: string
}

export interface LoginData {
  email: string
  password: string
}

export interface RegisterData {
  username: string
  email: string
  password: string
}

export interface AuthResponse {
  user: User
  accessToken: string
  refreshToken: string
}

// Room types
export interface Room {
  id: string
  name: string
  description: string
  participants: RoomParticipant[]
  isMuted: boolean
  createdBy: string
  createdAt: string
}

export interface RoomParticipant {
  userId: string
  username: string
  role: 'creator' | 'moderator' | 'member'
  joinedAt: string
}

export interface CreateRoomData {
  name: string
  description?: string
}

// Message types
export interface Message {
  id: string
  content: string
  senderId: string
  senderUsername: string
  roomId: string
  type: 'text' | 'system'
  timestamp: string
}

export interface SendMessageData {
  content: string
  roomId: string
}

// WebSocket message types
export interface WebSocketMessage {
  type: string
  data: any
  roomId?: string
  userId?: string
  timestamp: Date
}

// WebSocket event types
export type WebSocketEventType = 
  | 'connection'
  | 'room_joined'
  | 'room_left'
  | 'room_message'
  | 'system_message'
  | 'typing_indicator'
  | 'user_status'
  | 'user_joined_room'
  | 'user_left_room'
  | 'room_muted'
  | 'room_unmuted'
  | 'user_kicked'
  | 'kicked_from_room'
  | 'room_created'
  | 'room_history'
  | 'online_users'
  | 'user_rooms'
  | 'error'
  | 'pong'

// API Response types
export interface ApiResponse<T = any> {
  data?: T
  error?: string
  message?: string
}

// Auth context types
export interface AuthContextType {
  user: User | null
  token: string | null
  login: (data: LoginData) => Promise<void>
  register: (data: RegisterData) => Promise<void>
  logout: () => void
  isLoading: boolean
  error: string | null
  clearError: () => void
}

// Chat context types
export interface ChatContextType {
  rooms: Room[]
  currentRoom: Room | null
  messages: Message[]
  onlineUsers: string[]
  isConnected: boolean
  isLoading: boolean
  error: string | null
  typingUsers: string[]
  connectionStatus: any | null // ConnectionStatus from websocket.ts
  isReconnecting: boolean
  pendingMessages: any[] // QueuedMessage[] from messageQueue.ts
  joinRoom: (roomId: string) => void
  leaveRoom: (roomId: string) => void
  sendMessage: (content: string) => Promise<string | null>
  createRoom: (data: CreateRoomData) => void
  setTyping: (isTyping: boolean) => void
  clearError: () => void
  reconnect: () => Promise<void>
  resetConnection: () => void
  getConnectionStatus: () => any | null
  retryMessage: (messageId: string) => boolean
  retryAllFailedMessages: () => number
  getMessageDeliveryStatus: (messageId: string) => any | null
  getPendingMessages: () => any[]
  getMessageQueueStats: () => any
}