import { useState } from 'react'
import { useAuth } from '../contexts/AuthContext'
import { useChat } from '../contexts/ChatContext'
import { Sidebar } from './layout/Sidebar'
import { ChatHeader } from './layout/ChatHeader'
import { MessagesArea } from './layout/MessagesArea'
import { MessageInput } from './layout/MessageInput'
import { CreateRoomModal } from './modals/CreateRoomModal'
import { ConnectionStatus } from './ui/ConnectionStatus'
import type { Room } from '../types'

export function ChatApp() {
  const { user } = useAuth()
  const {
    rooms,
    currentRoom,
    messages,
    onlineUsers,
    isConnected,
    isReconnecting,
    joinRoom,
    sendMessage,
    createRoom,
    setTyping,
    error,
    clearError,
    reconnect
  } = useChat()
  
  const [showCreateRoomModal, setShowCreateRoomModal] = useState(false)

  const handleRoomSelect = (room: Room) => {
    if (room.id !== currentRoom?.id) {
      joinRoom(room.id)
    }
  }

  const handleCreateRoom = () => {
    setShowCreateRoomModal(true)
  }

  const handleSendMessage = async (content: string) => {
    const messageId = await sendMessage(content)
    return messageId !== null
  }

  const handleTypingStart = () => {
    setTyping(true)
  }

  const handleTypingStop = () => {
    setTyping(false)
  }

  const handleReconnect = async () => {
    try {
      await reconnect()
    } catch (error) {
      console.error('Manual reconnection failed:', error)
    }
  }

  // Show connection status when not connected
  if (!isConnected && !isReconnecting) {
    return (
      <div className="h-screen flex items-center justify-center bg-gray-100">
        <div className="text-center max-w-md mx-4">
          <div className="mb-6">
            <ConnectionStatus className="justify-center mb-4" showText />
            <h2 className="text-xl font-semibold text-gray-900 mb-2">Connection Lost</h2>
            <p className="text-gray-600 mb-4">
              Unable to connect to the chat server. Please check your internet connection and try again.
            </p>
          </div>
          
          {error && (
            <div className="mb-4 p-3 bg-red-100 border border-red-400 text-red-700 rounded">
              {error}
              <button 
                onClick={clearError}
                className="ml-2 text-red-800 hover:text-red-900"
              >
                ×
              </button>
            </div>
          )}

          <div className="space-y-3">
            <button
              onClick={handleReconnect}
              className="w-full px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors"
            >
              Try to Reconnect
            </button>
            
            <div className="text-sm text-gray-500">
              <p>Network Status: {navigator.onLine ? 'Online' : 'Offline'}</p>
            </div>
          </div>
        </div>
      </div>
    )
  }

  // Show reconnecting status
  if (isReconnecting) {
    return (
      <div className="h-screen flex items-center justify-center bg-gray-100">
        <div className="text-center">
          <ConnectionStatus className="justify-center mb-4" showText />
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500 mx-auto mb-4"></div>
          <p className="text-gray-600">Reconnecting to chat server...</p>
          <p className="text-sm text-gray-500 mt-2">Please wait while we restore your connection</p>
        </div>
      </div>
    )
  }

  return (
    <div className="h-screen flex bg-gray-100">
      <Sidebar
        rooms={rooms}
        currentRoom={currentRoom}
        onRoomSelect={handleRoomSelect}
        onCreateRoom={handleCreateRoom}
      />

      <div className="flex-1 flex flex-col">
        <ChatHeader 
          room={currentRoom} 
          onlineCount={onlineUsers.length}
        />
        
        <MessagesArea
          messages={messages}
          currentUserId={user?.id}
        />

        <MessageInput
          onSendMessage={handleSendMessage}
          onTypingStart={handleTypingStart}
          onTypingStop={handleTypingStop}
          disabled={!currentRoom || !isConnected}
        />
      </div>

      {showCreateRoomModal && (
        <CreateRoomModal
          onClose={() => setShowCreateRoomModal(false)}
          onCreateRoom={(data) => {
            createRoom(data)
            setShowCreateRoomModal(false)
          }}
        />
      )}

      {error && isConnected && (
        <div className="fixed top-4 right-4 p-4 bg-red-100 border border-red-400 text-red-700 rounded shadow-lg max-w-sm">
          <div className="flex items-start">
            <div className="flex-1">
              <p className="font-medium">Error</p>
              <p className="text-sm">{error}</p>
            </div>
            <button 
              onClick={clearError}
              className="ml-2 text-red-800 hover:text-red-900 font-bold"
            >
              ×
            </button>
          </div>
        </div>
      )}
    </div>
  )
}