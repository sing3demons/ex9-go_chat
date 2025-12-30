import React, { createContext, useContext, useReducer, useEffect, useRef } from 'react'
import type { Room, Message, CreateRoomData, ChatContextType } from '../types'
import { apiClient } from '../lib/api'
import { WebSocketClient, type ConnectionStatus } from '../lib/websocket'
import { MessageQueue, type QueuedMessage } from '../lib/messageQueue'
import { handleError, handleNetworkError, handleWebSocketError } from '../lib/errorHandler'
import { useAuth } from './AuthContext'

interface ChatState {
  rooms: Room[]
  currentRoom: Room | null
  messages: Message[]
  onlineUsers: string[]
  isConnected: boolean
  isLoading: boolean
  error: string | null
  typingUsers: string[]
  connectionStatus: ConnectionStatus | null
  isReconnecting: boolean
  pendingMessages: Map<string, QueuedMessage>
}

type ChatAction =
  | { type: 'SET_LOADING'; payload: boolean }
  | { type: 'SET_ERROR'; payload: string | null }
  | { type: 'SET_ROOMS'; payload: Room[] }
  | { type: 'ADD_ROOM'; payload: Room }
  | { type: 'UPDATE_ROOM'; payload: Room }
  | { type: 'SET_CURRENT_ROOM'; payload: Room | null }
  | { type: 'SET_MESSAGES'; payload: Message[] }
  | { type: 'ADD_MESSAGE'; payload: Message }
  | { type: 'SET_ONLINE_USERS'; payload: string[] }
  | { type: 'SET_CONNECTED'; payload: boolean }
  | { type: 'SET_TYPING_USERS'; payload: string[] }
  | { type: 'SET_CONNECTION_STATUS'; payload: ConnectionStatus }
  | { type: 'SET_RECONNECTING'; payload: boolean }
  | { type: 'UPDATE_PENDING_MESSAGE'; payload: QueuedMessage }
  | { type: 'REMOVE_PENDING_MESSAGE'; payload: string }
  | { type: 'CLEAR_CHAT' }

const initialState: ChatState = {
  rooms: [],
  currentRoom: null,
  messages: [],
  onlineUsers: [],
  isConnected: false,
  isLoading: false,
  error: null,
  typingUsers: [],
  connectionStatus: null,
  isReconnecting: false,
  pendingMessages: new Map(),
}

function chatReducer(state: ChatState, action: ChatAction): ChatState {
  switch (action.type) {
    case 'SET_LOADING':
      return { ...state, isLoading: action.payload }
    
    case 'SET_ERROR':
      return { ...state, error: action.payload }
    
    case 'SET_ROOMS':
      return { ...state, rooms: action.payload }
    
    case 'ADD_ROOM':
      return { ...state, rooms: [...state.rooms, action.payload] }
    
    case 'UPDATE_ROOM':
      return {
        ...state,
        rooms: state.rooms.map(room => 
          room.id === action.payload.id ? action.payload : room
        ),
        currentRoom: state.currentRoom?.id === action.payload.id ? action.payload : state.currentRoom
      }
    
    case 'SET_CURRENT_ROOM':
      return { ...state, currentRoom: action.payload, messages: [] }
    
    case 'SET_MESSAGES':
      return { ...state, messages: action.payload }
    
    case 'ADD_MESSAGE':
      return { ...state, messages: [...state.messages, action.payload] }
    
    case 'SET_ONLINE_USERS':
      return { ...state, onlineUsers: action.payload }
    
    case 'SET_CONNECTED':
      return { ...state, isConnected: action.payload }
    
    case 'SET_TYPING_USERS':
      return { ...state, typingUsers: action.payload }
    
    case 'SET_CONNECTION_STATUS':
      return { 
        ...state, 
        connectionStatus: action.payload,
        isConnected: action.payload.state === 'connected',
        isReconnecting: action.payload.state === 'reconnecting'
      }
    
    case 'SET_RECONNECTING':
      return { ...state, isReconnecting: action.payload }
    
    case 'UPDATE_PENDING_MESSAGE':
      const newPendingMessages = new Map(state.pendingMessages)
      newPendingMessages.set(action.payload.id, action.payload)
      return { ...state, pendingMessages: newPendingMessages }
    
    case 'REMOVE_PENDING_MESSAGE':
      const updatedPendingMessages = new Map(state.pendingMessages)
      updatedPendingMessages.delete(action.payload)
      return { ...state, pendingMessages: updatedPendingMessages }
    
    case 'CLEAR_CHAT':
      return initialState
    
    default:
      return state
  }
}

const ChatContext = createContext<ChatContextType | undefined>(undefined)

export function ChatProvider({ children }: { children: React.ReactNode }) {
  const [state, dispatch] = useReducer(chatReducer, initialState)
  const { user, token } = useAuth()
  const wsClient = useRef<WebSocketClient | null>(null)
  const messageQueue = useRef<MessageQueue | null>(null)

  // Initialize message queue
  useEffect(() => {
    const sendMessageFunction = async (roomId: string, content: string): Promise<boolean> => {
      if (!wsClient.current?.isConnected) return false
      return wsClient.current.sendMessage(roomId, content)
    }

    messageQueue.current = new MessageQueue(sendMessageFunction, 3)

    // Set up message queue event handlers
    messageQueue.current.on('message_queued', (message) => {
      dispatch({ type: 'UPDATE_PENDING_MESSAGE', payload: message })
    })

    messageQueue.current.on('message_sending', (message) => {
      dispatch({ type: 'UPDATE_PENDING_MESSAGE', payload: message })
    })

    messageQueue.current.on('message_sent', (message) => {
      dispatch({ type: 'UPDATE_PENDING_MESSAGE', payload: message })
      // Remove from pending messages after a delay
      setTimeout(() => {
        dispatch({ type: 'REMOVE_PENDING_MESSAGE', payload: message.id })
      }, 3000)
    })

    messageQueue.current.on('message_failed', (message) => {
      dispatch({ type: 'UPDATE_PENDING_MESSAGE', payload: message })
      dispatch({ type: 'SET_ERROR', payload: `Failed to send message: ${message.error}` })
    })

    messageQueue.current.on('message_retry', (message) => {
      dispatch({ type: 'UPDATE_PENDING_MESSAGE', payload: message })
    })

    return () => {
      if (messageQueue.current) {
        messageQueue.current.destroy()
        messageQueue.current = null
      }
    }
  }, [])

  // Initialize WebSocket connection when user is authenticated
  useEffect(() => {
    if (user && token) {
      const wsUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws/connect'
      wsClient.current = new WebSocketClient(wsUrl)

      // Set up WebSocket event handlers
      wsClient.current.on('connection', () => {
        dispatch({ type: 'SET_CONNECTED', payload: true })
        dispatch({ type: 'SET_ERROR', payload: null })
        // Load initial data
        loadRooms()
        loadOnlineUsers()
        // Retry any failed messages when reconnected
        if (messageQueue.current) {
          const retriedCount = messageQueue.current.retryAllFailed()
          if (retriedCount > 0) {
            console.log(`Retrying ${retriedCount} failed messages after reconnection`)
          }
        }
      })

      // Enhanced connection status handling
      wsClient.current.on('connection_status', (status: ConnectionStatus) => {
        dispatch({ type: 'SET_CONNECTION_STATUS', payload: status })
        
        // Handle different connection states
        switch (status.state) {
          case 'connected':
            dispatch({ type: 'SET_ERROR', payload: null })
            break
          case 'failed':
            dispatch({ type: 'SET_ERROR', payload: status.lastError || 'Connection failed' })
            break
          case 'reconnecting':
            dispatch({ type: 'SET_ERROR', payload: null })
            break
          case 'disconnected':
            if (status.lastError && status.lastError !== 'Manual disconnect') {
              dispatch({ type: 'SET_ERROR', payload: status.lastError })
            }
            break
        }
      })

      wsClient.current.on('room_message', (data) => {
        const message: Message = {
          id: data.id,
          content: data.content,
          senderId: data.sender_id,
          senderUsername: data.username,
          roomId: data.room_id || state.currentRoom?.id || '',
          type: 'text',
          timestamp: data.created_at,
        }
        dispatch({ type: 'ADD_MESSAGE', payload: message })
      })

      wsClient.current.on('system_message', (data) => {
        const message: Message = {
          id: data.id || Date.now().toString(),
          content: data.content,
          senderId: '',
          senderUsername: 'System',
          roomId: data.room_id || state.currentRoom?.id || '',
          type: 'system',
          timestamp: new Date().toISOString(),
        }
        dispatch({ type: 'ADD_MESSAGE', payload: message })
      })

      wsClient.current.on('room_joined', (data) => {
        if (data.room_id) {
          loadRoomDetails(data.room_id)
        }
      })

      wsClient.current.on('room_created', (data) => {
        if (data.room) {
          dispatch({ type: 'ADD_ROOM', payload: data.room })
        }
      })

      wsClient.current.on('online_users', (data) => {
        dispatch({ type: 'SET_ONLINE_USERS', payload: data.users || [] })
      })

      wsClient.current.on('user_rooms', (data) => {
        dispatch({ type: 'SET_ROOMS', payload: data.rooms || [] })
      })

      wsClient.current.on('room_history', (data) => {
        const messages = data.messages?.map((msg: any) => ({
          id: msg.id,
          content: msg.content,
          senderId: msg.sender_id,
          senderUsername: msg.username || 'Unknown',
          roomId: msg.room_id,
          type: msg.message_type,
          timestamp: msg.created_at,
        })) || []
        dispatch({ type: 'SET_MESSAGES', payload: messages })
      })

      wsClient.current.on('error', (data) => {
        dispatch({ type: 'SET_ERROR', payload: data.message || 'WebSocket error' })
      })

      // Connect to WebSocket
      wsClient.current.connect(token).catch((error) => {
        console.error('WebSocket connection failed:', error)
        dispatch({ type: 'SET_ERROR', payload: 'Failed to connect to chat server' })
      })

      return () => {
        if (wsClient.current) {
          wsClient.current.destroy()
          wsClient.current = null
        }
        dispatch({ type: 'SET_CONNECTED', payload: false })
      }
    }
  }, [user, token])

  const loadRooms = async () => {
    if (!wsClient.current?.isConnected) return
    wsClient.current.getUserRooms()
  }

  const loadOnlineUsers = async () => {
    if (!wsClient.current?.isConnected) return
    wsClient.current.getOnlineUsers()
  }

  const loadRoomDetails = async (roomId: string) => {
    try {
      const response = await apiClient.getRoom(roomId)
      if (response.data) {
        dispatch({ type: 'UPDATE_ROOM', payload: response.data })
      } else if (response.error) {
        handleNetworkError(new Error(response.error), {
          component: 'ChatContext',
          action: 'loadRoomDetails',
          roomId
        })
      }
    } catch (error) {
      handleNetworkError(error instanceof Error ? error : new Error('Failed to load room details'), {
        component: 'ChatContext',
        action: 'loadRoomDetails',
        roomId
      })
    }
  }

  const joinRoom = async (roomId: string) => {
    if (!wsClient.current?.isConnected) {
      handleWebSocketError(new Error('WebSocket not connected'), {
        component: 'ChatContext',
        action: 'joinRoom',
        roomId
      })
      return
    }

    try {
      // Join via API first
      const response = await apiClient.joinRoom(roomId)
      if (response.error) {
        handleNetworkError(new Error(response.error), {
          component: 'ChatContext',
          action: 'joinRoom',
          roomId
        })
        dispatch({ type: 'SET_ERROR', payload: response.error })
        return
      }

      // Then join via WebSocket
      const success = wsClient.current.joinRoom(roomId)
      if (!success) {
        const error = new Error('Failed to join room - connection lost')
        handleWebSocketError(error, {
          component: 'ChatContext',
          action: 'joinRoom',
          roomId
        })
        dispatch({ type: 'SET_ERROR', payload: error.message })
        return
      }
      
      // Get room details
      const roomResponse = await apiClient.getRoom(roomId)
      if (roomResponse.data) {
        dispatch({ type: 'SET_CURRENT_ROOM', payload: roomResponse.data })
        // Load room history
        wsClient.current.getRoomHistory(roomId, 50)
      } else if (roomResponse.error) {
        handleNetworkError(new Error(roomResponse.error), {
          component: 'ChatContext',
          action: 'joinRoom_getRoomDetails',
          roomId
        })
      }
    } catch (error) {
      const errorMessage = 'Failed to join room'
      handleError(error instanceof Error ? error : new Error(errorMessage), {
        component: 'ChatContext',
        action: 'joinRoom',
        roomId
      })
      dispatch({ type: 'SET_ERROR', payload: errorMessage })
    }
  }

  const leaveRoom = async (roomId: string) => {
    if (!wsClient.current?.isConnected) return

    try {
      // Leave via API first
      const response = await apiClient.leaveRoom(roomId)
      if (response.error) {
        dispatch({ type: 'SET_ERROR', payload: response.error })
        return
      }

      // Then leave via WebSocket
      wsClient.current.leaveRoom(roomId)
      
      // Clear current room if it's the one we're leaving
      if (state.currentRoom?.id === roomId) {
        dispatch({ type: 'SET_CURRENT_ROOM', payload: null })
      }
    } catch (error) {
      dispatch({ type: 'SET_ERROR', payload: 'Failed to leave room' })
    }
  }

  const sendMessage = async (content: string): Promise<string | null> => {
    if (!state.currentRoom) return null

    // Add optimistic message to UI immediately
    const optimisticMessage: Message = {
      id: `temp_${Date.now()}`,
      content,
      senderId: user?.id || '',
      senderUsername: user?.username || 'You',
      roomId: state.currentRoom.id,
      type: 'text',
      timestamp: new Date().toISOString(),
    }
    dispatch({ type: 'ADD_MESSAGE', payload: optimisticMessage })

    // Queue the message for reliable delivery
    if (messageQueue.current) {
      const messageId = messageQueue.current.enqueue(state.currentRoom.id, content)
      return messageId
    }

    return null
  }

  const createRoom = async (data: CreateRoomData) => {
    if (!wsClient.current?.isConnected) {
      handleWebSocketError(new Error('WebSocket not connected'), {
        component: 'ChatContext',
        action: 'createRoom'
      })
      return
    }

    try {
      // Create via API first
      const response = await apiClient.createRoom(data)
      if (response.error) {
        handleNetworkError(new Error(response.error), {
          component: 'ChatContext',
          action: 'createRoom'
        })
        dispatch({ type: 'SET_ERROR', payload: response.error })
        return
      }

      // Also create via WebSocket for real-time updates
      wsClient.current.createRoom(data.name, data.description)
      
      if (response.data) {
        dispatch({ type: 'ADD_ROOM', payload: response.data })
        // Auto-join the created room
        dispatch({ type: 'SET_CURRENT_ROOM', payload: response.data })
      }
    } catch (error) {
      const errorMessage = 'Failed to create room'
      handleError(error instanceof Error ? error : new Error(errorMessage), {
        component: 'ChatContext',
        action: 'createRoom'
      })
      dispatch({ type: 'SET_ERROR', payload: errorMessage })
    }
  }

  const setTyping = (isTyping: boolean) => {
    if (!wsClient.current?.isConnected || !state.currentRoom) return

    if (isTyping) {
      wsClient.current.startTyping(state.currentRoom.id)
    } else {
      wsClient.current.stopTyping(state.currentRoom.id)
    }
  }

  const clearError = () => {
    dispatch({ type: 'SET_ERROR', payload: null })
  }

  // Enhanced connection management functions
  const reconnect = async () => {
    if (wsClient.current) {
      try {
        await wsClient.current.reconnect()
      } catch (error) {
        dispatch({ type: 'SET_ERROR', payload: 'Manual reconnection failed' })
      }
    }
  }

  const resetConnection = () => {
    if (wsClient.current) {
      wsClient.current.resetReconnectionAttempts()
    }
  }

  const getConnectionStatus = () => {
    return wsClient.current?.getConnectionStatus() || null
  }

  // Message delivery functions
  const retryMessage = (messageId: string): boolean => {
    return messageQueue.current?.retryMessage(messageId) || false
  }

  const retryAllFailedMessages = (): number => {
    return messageQueue.current?.retryAllFailed() || 0
  }

  const getMessageDeliveryStatus = (messageId: string): QueuedMessage | null => {
    return messageQueue.current?.getMessageStatus(messageId) || null
  }

  const getPendingMessages = (): QueuedMessage[] => {
    return messageQueue.current?.getAllMessages() || []
  }

  const getMessageQueueStats = () => {
    return messageQueue.current?.getStats() || {
      total: 0,
      pending: 0,
      sending: 0,
      sent: 0,
      failed: 0,
    }
  }

  const value: ChatContextType = {
    rooms: state.rooms,
    currentRoom: state.currentRoom,
    messages: state.messages,
    onlineUsers: state.onlineUsers,
    isConnected: state.isConnected,
    isLoading: state.isLoading,
    error: state.error,
    typingUsers: state.typingUsers,
    connectionStatus: state.connectionStatus,
    isReconnecting: state.isReconnecting,
    pendingMessages: Array.from(state.pendingMessages.values()),
    joinRoom,
    leaveRoom,
    sendMessage,
    createRoom,
    setTyping,
    clearError,
    reconnect,
    resetConnection,
    getConnectionStatus,
    retryMessage,
    retryAllFailedMessages,
    getMessageDeliveryStatus,
    getPendingMessages,
    getMessageQueueStats,
  }

  return <ChatContext.Provider value={value}>{children}</ChatContext.Provider>
}

export function useChat() {
  const context = useContext(ChatContext)
  if (context === undefined) {
    throw new Error('useChat must be used within a ChatProvider')
  }
  return context
}