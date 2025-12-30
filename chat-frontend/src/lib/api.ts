import type { 
  User, 
  LoginData, 
  RegisterData, 
  AuthResponse, 
  Room, 
  CreateRoomData, 
  Message, 
  SendMessageData,
  ApiResponse 
} from '../types'

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

class ApiClient {
  private baseURL: string
  private token: string | null = null

  constructor(baseURL: string) {
    this.baseURL = baseURL
  }

  setToken(token: string | null) {
    this.token = token
  }

  private async request<T>(
    endpoint: string, 
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const url = `${this.baseURL}${endpoint}`
    
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string>),
    }

    if (this.token) {
      headers.Authorization = `Bearer ${this.token}`
    }

    try {
      const response = await fetch(url, {
        ...options,
        headers,
      })

      const data = await response.json()

      if (!response.ok) {
        return {
          error: data.error || data.message || `HTTP ${response.status}`,
        }
      }

      return { data }
    } catch (error) {
      return {
        error: error instanceof Error ? error.message : 'Network error',
      }
    }
  }

  // Authentication endpoints
  async register(userData: RegisterData): Promise<ApiResponse<AuthResponse>> {
    return this.request<AuthResponse>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(userData),
    })
  }

  async login(loginData: LoginData): Promise<ApiResponse<AuthResponse>> {
    return this.request<AuthResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(loginData),
    })
  }

  async refreshToken(refreshToken: string): Promise<ApiResponse<AuthResponse>> {
    return this.request<AuthResponse>('/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
  }

  async logout(): Promise<ApiResponse<void>> {
    return this.request<void>('/auth/logout', {
      method: 'POST',
    })
  }

  async getProfile(): Promise<ApiResponse<User>> {
    return this.request<User>('/auth/profile')
  }

  // User endpoints
  async getUserProfile(): Promise<ApiResponse<User>> {
    return this.request<User>('/users/profile')
  }

  async updateProfile(updates: Partial<User>): Promise<ApiResponse<User>> {
    return this.request<User>('/users/profile', {
      method: 'PUT',
      body: JSON.stringify(updates),
    })
  }

  async getOnlineUsers(): Promise<ApiResponse<User[]>> {
    return this.request<User[]>('/users/online')
  }

  async updateOnlineStatus(isOnline: boolean): Promise<ApiResponse<void>> {
    return this.request<void>('/users/status', {
      method: 'PUT',
      body: JSON.stringify({ is_online: isOnline }),
    })
  }

  // Room endpoints
  async createRoom(roomData: CreateRoomData): Promise<ApiResponse<Room>> {
    return this.request<Room>('/rooms', {
      method: 'POST',
      body: JSON.stringify(roomData),
    })
  }

  async getUserRooms(): Promise<ApiResponse<Room[]>> {
    return this.request<Room[]>('/rooms')
  }

  async getRoom(roomId: string): Promise<ApiResponse<Room>> {
    return this.request<Room>(`/rooms/${roomId}`)
  }

  async updateRoom(roomId: string, updates: Partial<Room>): Promise<ApiResponse<Room>> {
    return this.request<Room>(`/rooms/${roomId}`, {
      method: 'PUT',
      body: JSON.stringify(updates),
    })
  }

  async deleteRoom(roomId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}`, {
      method: 'DELETE',
    })
  }

  async joinRoom(roomId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}/join`, {
      method: 'POST',
    })
  }

  async leaveRoom(roomId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}/leave`, {
      method: 'POST',
    })
  }

  async getRoomParticipants(roomId: string): Promise<ApiResponse<User[]>> {
    return this.request<User[]>(`/rooms/${roomId}/participants`)
  }

  async kickUser(roomId: string, userId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}/kick`, {
      method: 'POST',
      body: JSON.stringify({ user_id: userId }),
    })
  }

  async muteRoom(roomId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}/mute`, {
      method: 'POST',
    })
  }

  async unmuteRoom(roomId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/rooms/${roomId}/unmute`, {
      method: 'POST',
    })
  }

  // Message endpoints
  async sendMessage(roomId: string, messageData: SendMessageData): Promise<ApiResponse<Message>> {
    return this.request<Message>(`/rooms/${roomId}/messages`, {
      method: 'POST',
      body: JSON.stringify(messageData),
    })
  }

  async getRoomMessages(
    roomId: string, 
    limit = 50, 
    offset = 0
  ): Promise<ApiResponse<Message[]>> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    })
    return this.request<Message[]>(`/rooms/${roomId}/messages?${params}`)
  }

  async getRecentRoomMessages(
    roomId: string, 
    limit = 50
  ): Promise<ApiResponse<Message[]>> {
    const params = new URLSearchParams({ limit: limit.toString() })
    return this.request<Message[]>(`/rooms/${roomId}/messages/recent?${params}`)
  }

  async searchMessages(
    roomId: string, 
    query: string, 
    limit = 50
  ): Promise<ApiResponse<Message[]>> {
    const params = new URLSearchParams({
      q: query,
      limit: limit.toString(),
    })
    return this.request<Message[]>(`/rooms/${roomId}/messages/search?${params}`)
  }

  async getMessage(messageId: string): Promise<ApiResponse<Message>> {
    return this.request<Message>(`/messages/${messageId}`)
  }

  async updateMessage(messageId: string, content: string): Promise<ApiResponse<Message>> {
    return this.request<Message>(`/messages/${messageId}`, {
      method: 'PUT',
      body: JSON.stringify({ content }),
    })
  }

  async deleteMessage(messageId: string): Promise<ApiResponse<void>> {
    return this.request<void>(`/messages/${messageId}`, {
      method: 'DELETE',
    })
  }

  // Health check
  async healthCheck(): Promise<ApiResponse<{ status: string; message: string }>> {
    return this.request<{ status: string; message: string }>('/health')
  }
}

export const apiClient = new ApiClient(API_BASE_URL)