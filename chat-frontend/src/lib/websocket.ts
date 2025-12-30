import type { WebSocketMessage, WebSocketEventType } from '../types'

export type ConnectionState = 'disconnected' | 'connecting' | 'connected' | 'reconnecting' | 'failed'

export interface ConnectionStatus {
  state: ConnectionState
  reconnectAttempts: number
  maxReconnectAttempts: number
  lastError?: string
  lastConnected?: Date
  lastDisconnected?: Date
}

export class WebSocketClient {
  private ws: WebSocket | null = null
  private url: string
  private token: string | null = null
  private reconnectAttempts = 0
  private maxReconnectAttempts = 5
  private reconnectDelay = 1000
  private maxReconnectDelay = 30000
  private eventHandlers: Map<WebSocketEventType, ((data: any) => void)[]> = new Map()
  private isConnecting = false
  private reconnectTimer: number | null = null
  private heartbeatTimer: number | null = null
  private heartbeatInterval = 30000 // 30 seconds
  private lastPongReceived: Date | null = null
  private connectionStatus: ConnectionStatus
  private isManualDisconnect = false
  private networkOnlineHandler: (() => void) | null = null
  private networkOfflineHandler: (() => void) | null = null

  constructor(url: string) {
    this.url = url
    this.connectionStatus = {
      state: 'disconnected',
      reconnectAttempts: 0,
      maxReconnectAttempts: this.maxReconnectAttempts
    }
    this.setupNetworkListeners()
  }

  private setupNetworkListeners() {
    // Listen for network status changes
    this.networkOnlineHandler = () => {
      console.log('Network came back online, attempting to reconnect...')
      if (this.connectionStatus.state === 'disconnected' && !this.isManualDisconnect) {
        this.attemptReconnect()
      }
    }

    this.networkOfflineHandler = () => {
      console.log('Network went offline')
      this.updateConnectionStatus('disconnected', 'Network offline')
      this.emit('connection_status', this.connectionStatus)
    }

    if (typeof window !== 'undefined') {
      window.addEventListener('online', this.networkOnlineHandler)
      window.addEventListener('offline', this.networkOfflineHandler)
    }
  }

  private updateConnectionStatus(state: ConnectionState, error?: string) {
    this.connectionStatus.state = state
    this.connectionStatus.reconnectAttempts = this.reconnectAttempts
    
    if (error) {
      this.connectionStatus.lastError = error
    }

    if (state === 'connected') {
      this.connectionStatus.lastConnected = new Date()
      this.connectionStatus.lastError = undefined
    } else if (state === 'disconnected') {
      this.connectionStatus.lastDisconnected = new Date()
    }
  }

  connect(token: string): Promise<void> {
    return new Promise((resolve, reject) => {
      if (this.isConnecting || (this.ws && this.ws.readyState === WebSocket.CONNECTING)) {
        return
      }

      this.isConnecting = true
      this.isManualDisconnect = false
      this.token = token
      this.updateConnectionStatus('connecting')
      this.emit('connection_status', this.connectionStatus)

      try {
        // Add token as query parameter for authentication
        const wsUrl = `${this.url}?token=${encodeURIComponent(token)}`
        this.ws = new WebSocket(wsUrl)

        const connectionTimeout = setTimeout(() => {
          if (this.ws && this.ws.readyState === WebSocket.CONNECTING) {
            this.ws.close()
            this.isConnecting = false
            this.updateConnectionStatus('failed', 'Connection timeout')
            this.emit('connection_status', this.connectionStatus)
            reject(new Error('Connection timeout'))
          }
        }, 10000) // 10 second timeout

        this.ws.onopen = () => {
          console.log('WebSocket connected')
          clearTimeout(connectionTimeout)
          this.isConnecting = false
          this.reconnectAttempts = 0
          this.updateConnectionStatus('connected')
          this.startHeartbeat()
          this.emit('connection', { status: 'connected' })
          this.emit('connection_status', this.connectionStatus)
          resolve()
        }

        this.ws.onmessage = (event) => {
          try {
            const message: WebSocketMessage = JSON.parse(event.data)
            
            // Handle pong messages for heartbeat
            if (message.type === 'pong') {
              this.lastPongReceived = new Date()
              return
            }
            
            this.handleMessage(message)
          } catch (error) {
            console.error('Failed to parse WebSocket message:', error)
            this.emit('error', { message: 'Failed to parse message', error })
          }
        }

        this.ws.onclose = (event) => {
          console.log('WebSocket disconnected:', event.code, event.reason)
          clearTimeout(connectionTimeout)
          this.isConnecting = false
          this.ws = null
          this.stopHeartbeat()
          
          const reason = this.getCloseReason(event.code)
          this.updateConnectionStatus('disconnected', reason)
          this.emit('connection_status', this.connectionStatus)
          
          // Only attempt reconnection if it wasn't a manual disconnect and we haven't exceeded max attempts
          if (!this.isManualDisconnect && !event.wasClean && this.reconnectAttempts < this.maxReconnectAttempts) {
            this.scheduleReconnect()
          } else if (this.reconnectAttempts >= this.maxReconnectAttempts) {
            this.updateConnectionStatus('failed', 'Max reconnection attempts exceeded')
            this.emit('connection_status', this.connectionStatus)
          }
        }

        this.ws.onerror = (error) => {
          console.error('WebSocket error:', error)
          clearTimeout(connectionTimeout)
          this.isConnecting = false
          this.updateConnectionStatus('failed', 'WebSocket error')
          this.emit('connection_status', this.connectionStatus)
          reject(error)
        }
      } catch (error) {
        this.isConnecting = false
        this.updateConnectionStatus('failed', error instanceof Error ? error.message : 'Unknown error')
        this.emit('connection_status', this.connectionStatus)
        reject(error)
      }
    })
  }

  disconnect() {
    this.isManualDisconnect = true
    this.clearReconnectTimer()
    this.stopHeartbeat()
    
    if (this.ws) {
      this.ws.close(1000, 'Client disconnect')
      this.ws = null
    }
    
    this.reconnectAttempts = this.maxReconnectAttempts // Prevent reconnection
    this.updateConnectionStatus('disconnected', 'Manual disconnect')
    this.emit('connection_status', this.connectionStatus)
  }

  private getCloseReason(code: number): string {
    switch (code) {
      case 1000: return 'Normal closure'
      case 1001: return 'Going away'
      case 1002: return 'Protocol error'
      case 1003: return 'Unsupported data'
      case 1006: return 'Abnormal closure'
      case 1007: return 'Invalid frame payload data'
      case 1008: return 'Policy violation'
      case 1009: return 'Message too big'
      case 1011: return 'Internal server error'
      case 1015: return 'TLS handshake failure'
      default: return `Unknown close code: ${code}`
    }
  }

  private scheduleReconnect() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
    }

    this.reconnectAttempts++
    const delay = Math.min(
      this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1),
      this.maxReconnectDelay
    )
    
    console.log(`Attempting to reconnect in ${delay}ms (attempt ${this.reconnectAttempts}/${this.maxReconnectAttempts})`)
    this.updateConnectionStatus('reconnecting', `Reconnecting in ${Math.round(delay / 1000)}s`)
    this.emit('connection_status', this.connectionStatus)
    
    this.reconnectTimer = setTimeout(() => {
      this.attemptReconnect()
    }, delay) as unknown as number
  }

  private attemptReconnect() {
    if (this.token && !this.isManualDisconnect) {
      this.connect(this.token).catch((error) => {
        console.error('Reconnection failed:', error)
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
          this.scheduleReconnect()
        }
      })
    }
  }

  private clearReconnectTimer() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
  }

  private startHeartbeat() {
    this.stopHeartbeat()
    this.lastPongReceived = new Date()
    
    this.heartbeatTimer = setInterval(() => {
      if (this.isConnected) {
        // Check if we received a pong recently
        const now = new Date()
        const timeSinceLastPong = this.lastPongReceived ? now.getTime() - this.lastPongReceived.getTime() : Infinity
        
        if (timeSinceLastPong > this.heartbeatInterval * 2) {
          console.warn('Heartbeat timeout, connection may be stale')
          this.ws?.close(1006, 'Heartbeat timeout')
          return
        }
        
        this.ping()
      }
    }, this.heartbeatInterval) as unknown as number
  }

  private stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
      this.heartbeatTimer = null
    }
  }

  private handleMessage(message: WebSocketMessage) {
    const handlers = this.eventHandlers.get(message.type as WebSocketEventType)
    if (handlers) {
      handlers.forEach(handler => handler(message.data))
    }
  }

  send(type: string, data: any, roomId?: string): boolean {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      console.warn('WebSocket is not connected, cannot send message:', type)
      return false
    }

    try {
      const message: WebSocketMessage = {
        type,
        data,
        roomId,
        timestamp: new Date()
      }

      this.ws.send(JSON.stringify(message))
      return true
    } catch (error) {
      console.error('Failed to send WebSocket message:', error)
      this.emit('error', { message: 'Failed to send message', error })
      return false
    }
  }

  // Event handling methods
  on(event: WebSocketEventType | 'connection_status', handler: (data: any) => void) {
    if (!this.eventHandlers.has(event as WebSocketEventType)) {
      this.eventHandlers.set(event as WebSocketEventType, [])
    }
    this.eventHandlers.get(event as WebSocketEventType)!.push(handler)
  }

  off(event: WebSocketEventType | 'connection_status', handler: (data: any) => void) {
    const handlers = this.eventHandlers.get(event as WebSocketEventType)
    if (handlers) {
      const index = handlers.indexOf(handler)
      if (index > -1) {
        handlers.splice(index, 1)
      }
    }
  }

  private emit(event: WebSocketEventType | 'connection_status', data: any) {
    const handlers = this.eventHandlers.get(event as WebSocketEventType)
    if (handlers) {
      handlers.forEach(handler => handler(data))
    }
  }

  // Manual reconnection
  reconnect(): Promise<void> {
    if (this.token) {
      this.isManualDisconnect = false
      this.reconnectAttempts = 0
      return this.connect(this.token)
    }
    return Promise.reject(new Error('No token available for reconnection'))
  }

  // Reset connection attempts
  resetReconnectionAttempts() {
    this.reconnectAttempts = 0
    this.updateConnectionStatus(this.connectionStatus.state)
    this.emit('connection_status', this.connectionStatus)
  }

  // Get connection status
  getConnectionStatus(): ConnectionStatus {
    return { ...this.connectionStatus }
  }

  // Chat-specific methods
  joinRoom(roomId: string): boolean {
    return this.send('join_room', { room_id: roomId })
  }

  leaveRoom(roomId: string): boolean {
    return this.send('leave_room', { room_id: roomId })
  }

  sendMessage(roomId: string, content: string): boolean {
    return this.send('send_message', { room_id: roomId, content })
  }

  startTyping(roomId: string): boolean {
    return this.send('typing_start', { room_id: roomId })
  }

  stopTyping(roomId: string): boolean {
    return this.send('typing_stop', { room_id: roomId })
  }

  createRoom(name: string, description?: string): boolean {
    return this.send('create_room', { name, description })
  }

  getRoomHistory(roomId: string, limit = 50): boolean {
    return this.send('get_room_history', { room_id: roomId, limit })
  }

  getOnlineUsers(): boolean {
    return this.send('get_online_users', {})
  }

  getUserRooms(): boolean {
    return this.send('get_user_rooms', {})
  }

  kickUser(roomId: string, userId: string): boolean {
    return this.send('kick_user', { room_id: roomId, user_id: userId })
  }

  muteRoom(roomId: string): boolean {
    return this.send('mute_room', { room_id: roomId })
  }

  unmuteRoom(roomId: string): boolean {
    return this.send('unmute_room', { room_id: roomId })
  }

  ping(): boolean {
    return this.send('ping', {})
  }

  // Connection status
  get isConnected(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN
  }

  get connectionState(): string {
    if (!this.ws) return 'disconnected'
    
    switch (this.ws.readyState) {
      case WebSocket.CONNECTING: return 'connecting'
      case WebSocket.OPEN: return 'connected'
      case WebSocket.CLOSING: return 'closing'
      case WebSocket.CLOSED: return 'disconnected'
      default: return 'unknown'
    }
  }

  // Cleanup
  destroy() {
    this.disconnect()
    this.clearReconnectTimer()
    this.stopHeartbeat()
    
    // Remove network listeners
    if (typeof window !== 'undefined' && this.networkOnlineHandler && this.networkOfflineHandler) {
      window.removeEventListener('online', this.networkOnlineHandler)
      window.removeEventListener('offline', this.networkOfflineHandler)
    }
    
    this.eventHandlers.clear()
  }
}