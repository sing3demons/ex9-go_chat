import { useState } from 'react'
import { useChat } from '../../contexts/ChatContext'
import { ConnectionStatus } from './ConnectionStatus'

interface ConnectionPanelProps {
  onClose?: () => void
}

export function ConnectionPanel({ onClose }: ConnectionPanelProps) {
  const { 
    isConnected, 
    isReconnecting, 
    connectionStatus, 
    reconnect, 
    resetConnection,
    error 
  } = useChat()
  
  const [isReconnecting_, setIsReconnecting] = useState(false)

  const handleReconnect = async () => {
    setIsReconnecting(true)
    try {
      await reconnect()
    } catch (error) {
      console.error('Manual reconnection failed:', error)
    } finally {
      setIsReconnecting(false)
    }
  }

  const handleResetConnection = () => {
    resetConnection()
  }

  const formatTime = (date: Date | undefined) => {
    if (!date) return 'Never'
    return new Date(date).toLocaleString()
  }

  const getStateColor = (state: string) => {
    switch (state) {
      case 'connected': return 'text-green-600'
      case 'connecting': return 'text-blue-600'
      case 'reconnecting': return 'text-yellow-600'
      case 'failed': return 'text-red-600'
      case 'disconnected': return 'text-gray-600'
      default: return 'text-gray-600'
    }
  }

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg p-6 w-full max-w-md mx-4">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-xl font-semibold text-gray-900">Connection Status</h2>
          {onClose && (
            <button
              onClick={onClose}
              className="text-gray-400 hover:text-gray-600"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          )}
        </div>

        <div className="space-y-4">
          {/* Current Status */}
          <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
            <span className="font-medium">Current Status:</span>
            <div className="flex items-center space-x-2">
              <ConnectionStatus showText />
            </div>
          </div>

          {/* Connection Details */}
          {connectionStatus && (
            <div className="space-y-2 text-sm">
              <div className="flex justify-between">
                <span className="text-gray-600">State:</span>
                <span className={`font-medium ${getStateColor(connectionStatus.state)}`}>
                  {connectionStatus.state}
                </span>
              </div>
              
              <div className="flex justify-between">
                <span className="text-gray-600">Reconnect Attempts:</span>
                <span className="font-medium">
                  {connectionStatus.reconnectAttempts}/{connectionStatus.maxReconnectAttempts}
                </span>
              </div>

              <div className="flex justify-between">
                <span className="text-gray-600">Last Connected:</span>
                <span className="font-medium text-green-600">
                  {formatTime(connectionStatus.lastConnected)}
                </span>
              </div>

              <div className="flex justify-between">
                <span className="text-gray-600">Last Disconnected:</span>
                <span className="font-medium text-red-600">
                  {formatTime(connectionStatus.lastDisconnected)}
                </span>
              </div>

              {connectionStatus.lastError && (
                <div className="mt-2 p-2 bg-red-50 border border-red-200 rounded">
                  <span className="text-red-700 text-sm">
                    <strong>Error:</strong> {connectionStatus.lastError}
                  </span>
                </div>
              )}
            </div>
          )}

          {/* Current Error */}
          {error && (
            <div className="p-3 bg-red-50 border border-red-200 rounded-lg">
              <span className="text-red-700 text-sm">
                <strong>Current Error:</strong> {error}
              </span>
            </div>
          )}

          {/* Action Buttons */}
          <div className="flex space-x-3 pt-4">
            {!isConnected && !isReconnecting && (
              <button
                onClick={handleReconnect}
                disabled={isReconnecting_}
                className="flex-1 px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {isReconnecting_ ? 'Reconnecting...' : 'Reconnect'}
              </button>
            )}

            {connectionStatus?.reconnectAttempts > 0 && (
              <button
                onClick={handleResetConnection}
                className="flex-1 px-4 py-2 bg-gray-600 text-white rounded-md hover:bg-gray-700"
              >
                Reset Attempts
              </button>
            )}

            {onClose && (
              <button
                onClick={onClose}
                className="px-4 py-2 bg-gray-100 text-gray-700 rounded-md hover:bg-gray-200"
              >
                Close
              </button>
            )}
          </div>

          {/* Network Status */}
          <div className="pt-2 border-t border-gray-200">
            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-600">Network Status:</span>
              <span className={`font-medium ${navigator.onLine ? 'text-green-600' : 'text-red-600'}`}>
                {navigator.onLine ? 'Online' : 'Offline'}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}