import { useChat } from '../../contexts/ChatContext'

interface MessageDeliveryStatusProps {
  messageId?: string
  className?: string
}

export function MessageDeliveryStatus({ messageId, className = '' }: MessageDeliveryStatusProps) {
  const { getMessageDeliveryStatus, retryMessage } = useChat()

  if (!messageId) return null

  const deliveryStatus = getMessageDeliveryStatus(messageId)
  if (!deliveryStatus) return null

  const getStatusIcon = () => {
    switch (deliveryStatus.status) {
      case 'pending':
        return (
          <div className="w-3 h-3 border border-gray-400 border-t-transparent rounded-full animate-spin" title="Queued for sending" />
        )
      case 'sending':
        return (
          <div className="w-3 h-3 border border-blue-500 border-t-transparent rounded-full animate-spin" title="Sending..." />
        )
      case 'sent':
        return (
          <svg className="w-3 h-3 text-green-500" fill="currentColor" viewBox="0 0 20 20">
            <title>Sent</title>
            <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
          </svg>
        )
      case 'failed':
        return (
          <button
            onClick={() => retryMessage(messageId)}
            className="w-3 h-3 text-red-500 hover:text-red-700 transition-colors"
            title={`Failed to send (${deliveryStatus.attempts}/${deliveryStatus.maxAttempts}). Click to retry.`}
          >
            <svg fill="currentColor" viewBox="0 0 20 20">
              <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
            </svg>
          </button>
        )
      default:
        return null
    }
  }

  const getStatusText = () => {
    switch (deliveryStatus.status) {
      case 'pending': return 'Queued'
      case 'sending': return 'Sending...'
      case 'sent': return 'Sent'
      case 'failed': return `Failed (${deliveryStatus.attempts}/${deliveryStatus.maxAttempts})`
      default: return ''
    }
  }

  return (
    <div className={`flex items-center space-x-1 ${className}`}>
      {getStatusIcon()}
      <span className="text-xs text-gray-500">{getStatusText()}</span>
    </div>
  )
}