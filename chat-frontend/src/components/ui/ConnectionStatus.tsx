import { useChat } from '../../contexts/ChatContext'

interface ConnectionStatusProps {
  className?: string
  showText?: boolean
}

export function ConnectionStatus({ className = '', showText = false }: ConnectionStatusProps) {
  const { isConnected, isReconnecting, connectionStatus } = useChat()

  const getStatusColor = () => {
    if (isReconnecting) return 'bg-yellow-500'
    if (isConnected) return 'bg-green-500'
    return 'bg-red-500'
  }

  const getStatusText = () => {
    if (isReconnecting) {
      const attempts = connectionStatus?.reconnectAttempts || 0
      const maxAttempts = connectionStatus?.maxReconnectAttempts || 5
      return `Reconnecting... (${attempts}/${maxAttempts})`
    }
    if (isConnected) return 'Connected'
    return connectionStatus?.lastError || 'Disconnected'
  }

  const getStatusTitle = () => {
    if (connectionStatus?.lastConnected) {
      const lastConnected = new Date(connectionStatus.lastConnected).toLocaleTimeString()
      return `Last connected: ${lastConnected}`
    }
    if (connectionStatus?.lastDisconnected) {
      const lastDisconnected = new Date(connectionStatus.lastDisconnected).toLocaleTimeString()
      return `Last disconnected: ${lastDisconnected}`
    }
    return getStatusText()
  }

  return (
    <div className={`flex items-center space-x-2 ${className}`} title={getStatusTitle()}>
      <div className={`w-2 h-2 rounded-full ${getStatusColor()} ${isReconnecting ? 'animate-pulse' : ''}`} />
      {showText && (
        <span className={`text-sm ${isConnected ? 'text-green-600' : isReconnecting ? 'text-yellow-600' : 'text-red-600'}`}>
          {getStatusText()}
        </span>
      )}
    </div>
  )
}