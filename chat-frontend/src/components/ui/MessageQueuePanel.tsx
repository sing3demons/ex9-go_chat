import { useState } from 'react'
import { useChat } from '../../contexts/ChatContext'

interface MessageQueuePanelProps {
  onClose?: () => void
}

export function MessageQueuePanel({ onClose }: MessageQueuePanelProps) {
  const { 
    pendingMessages, 
    getMessageQueueStats, 
    retryMessage, 
    retryAllFailedMessages 
  } = useChat()
  
  const [isRetrying, setIsRetrying] = useState(false)
  const stats = getMessageQueueStats()

  const handleRetryAll = async () => {
    setIsRetrying(true)
    try {
      const retriedCount = retryAllFailedMessages()
      console.log(`Retried ${retriedCount} failed messages`)
    } finally {
      setIsRetrying(false)
    }
  }

  const handleRetryMessage = (messageId: string) => {
    retryMessage(messageId)
  }

  const formatTime = (date: Date) => {
    return new Date(date).toLocaleTimeString()
  }

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'sent': return 'text-green-600'
      case 'sending': return 'text-blue-600'
      case 'pending': return 'text-yellow-600'
      case 'failed': return 'text-red-600'
      default: return 'text-gray-600'
    }
  }

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'sent':
        return (
          <svg className="w-4 h-4 text-green-500" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
          </svg>
        )
      case 'sending':
        return (
          <div className="w-4 h-4 border border-blue-500 border-t-transparent rounded-full animate-spin" />
        )
      case 'pending':
        return (
          <div className="w-4 h-4 border border-yellow-500 border-t-transparent rounded-full animate-spin" />
        )
      case 'failed':
        return (
          <svg className="w-4 h-4 text-red-500" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
          </svg>
        )
      default:
        return null
    }
  }

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg p-6 w-full max-w-2xl mx-4 max-h-[80vh] overflow-hidden flex flex-col">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-xl font-semibold text-gray-900">Message Queue</h2>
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

        {/* Queue Statistics */}
        <div className="grid grid-cols-5 gap-4 mb-6">
          <div className="text-center p-3 bg-gray-50 rounded-lg">
            <div className="text-2xl font-bold text-gray-900">{stats.total}</div>
            <div className="text-sm text-gray-600">Total</div>
          </div>
          <div className="text-center p-3 bg-yellow-50 rounded-lg">
            <div className="text-2xl font-bold text-yellow-600">{stats.pending}</div>
            <div className="text-sm text-gray-600">Pending</div>
          </div>
          <div className="text-center p-3 bg-blue-50 rounded-lg">
            <div className="text-2xl font-bold text-blue-600">{stats.sending}</div>
            <div className="text-sm text-gray-600">Sending</div>
          </div>
          <div className="text-center p-3 bg-green-50 rounded-lg">
            <div className="text-2xl font-bold text-green-600">{stats.sent}</div>
            <div className="text-sm text-gray-600">Sent</div>
          </div>
          <div className="text-center p-3 bg-red-50 rounded-lg">
            <div className="text-2xl font-bold text-red-600">{stats.failed}</div>
            <div className="text-sm text-gray-600">Failed</div>
          </div>
        </div>

        {/* Action Buttons */}
        {stats.failed > 0 && (
          <div className="mb-4">
            <button
              onClick={handleRetryAll}
              disabled={isRetrying}
              className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isRetrying ? 'Retrying...' : `Retry All Failed (${stats.failed})`}
            </button>
          </div>
        )}

        {/* Message List */}
        <div className="flex-1 overflow-y-auto">
          {pendingMessages.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              <svg className="w-12 h-12 mx-auto mb-4 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2 2v-5m16 0h-2M4 13h2m0 0V9a2 2 0 012-2h2m0 0V6a2 2 0 012-2h2.586a1 1 0 01.707.293l2.414 2.414A1 1 0 0016 7.414V9" />
              </svg>
              <p>No messages in queue</p>
            </div>
          ) : (
            <div className="space-y-3">
              {pendingMessages.map((message) => (
                <div
                  key={message.id}
                  className="p-4 border border-gray-200 rounded-lg hover:bg-gray-50"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center space-x-2 mb-2">
                        {getStatusIcon(message.status)}
                        <span className={`text-sm font-medium ${getStatusColor(message.status)}`}>
                          {message.status.toUpperCase()}
                        </span>
                        <span className="text-xs text-gray-500">
                          {message.attempts}/{message.maxAttempts} attempts
                        </span>
                      </div>
                      
                      <p className="text-sm text-gray-900 mb-2 truncate">
                        {message.content}
                      </p>
                      
                      <div className="text-xs text-gray-500 space-y-1">
                        <div>Queued: {formatTime(message.timestamp)}</div>
                        {message.lastAttempt && (
                          <div>Last attempt: {formatTime(message.lastAttempt)}</div>
                        )}
                        {message.error && (
                          <div className="text-red-600">Error: {message.error}</div>
                        )}
                      </div>
                    </div>
                    
                    {message.status === 'failed' && (
                      <button
                        onClick={() => handleRetryMessage(message.id)}
                        className="ml-4 px-3 py-1 text-sm bg-blue-100 text-blue-700 rounded hover:bg-blue-200 transition-colors"
                      >
                        Retry
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Close Button */}
        {onClose && (
          <div className="mt-4 pt-4 border-t border-gray-200">
            <button
              onClick={onClose}
              className="w-full px-4 py-2 bg-gray-100 text-gray-700 rounded-md hover:bg-gray-200"
            >
              Close
            </button>
          </div>
        )}
      </div>
    </div>
  )
}