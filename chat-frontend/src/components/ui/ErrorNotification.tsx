import { useState, useEffect } from 'react'

export interface ErrorNotificationProps {
  error: Error | string | null
  type?: 'error' | 'warning' | 'info'
  duration?: number
  onClose?: () => void
  onRetry?: () => void
  showRetry?: boolean
  persistent?: boolean
}

export function ErrorNotification({
  error,
  type = 'error',
  duration = 5000,
  onClose,
  onRetry,
  showRetry = false,
  persistent = false
}: ErrorNotificationProps) {
  const [isVisible, setIsVisible] = useState(!!error)
  const [isClosing, setIsClosing] = useState(false)

  useEffect(() => {
    if (error) {
      setIsVisible(true)
      setIsClosing(false)

      if (!persistent && duration > 0) {
        const timer = setTimeout(() => {
          handleClose()
        }, duration)

        return () => clearTimeout(timer)
      }
    } else {
      setIsVisible(false)
    }
  }, [error, duration, persistent])

  const handleClose = () => {
    setIsClosing(true)
    setTimeout(() => {
      setIsVisible(false)
      setIsClosing(false)
      if (onClose) {
        onClose()
      }
    }, 300) // Animation duration
  }

  const handleRetry = () => {
    if (onRetry) {
      onRetry()
    }
    handleClose()
  }

  if (!isVisible || !error) {
    return null
  }

  const errorMessage = error instanceof Error ? error.message : error

  const getTypeStyles = () => {
    switch (type) {
      case 'warning':
        return {
          bg: 'bg-yellow-50',
          border: 'border-yellow-200',
          text: 'text-yellow-800',
          icon: 'text-yellow-400'
        }
      case 'info':
        return {
          bg: 'bg-blue-50',
          border: 'border-blue-200',
          text: 'text-blue-800',
          icon: 'text-blue-400'
        }
      default:
        return {
          bg: 'bg-red-50',
          border: 'border-red-200',
          text: 'text-red-800',
          icon: 'text-red-400'
        }
    }
  }

  const getIcon = () => {
    switch (type) {
      case 'warning':
        return (
          <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
          </svg>
        )
      case 'info':
        return (
          <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
          </svg>
        )
      default:
        return (
          <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
          </svg>
        )
    }
  }

  const styles = getTypeStyles()

  return (
    <div
      className={`fixed top-4 right-4 max-w-sm w-full z-50 transform transition-all duration-300 ${
        isClosing ? 'translate-x-full opacity-0' : 'translate-x-0 opacity-100'
      }`}
    >
      <div className={`rounded-lg p-4 shadow-lg ${styles.bg} ${styles.border} border`}>
        <div className="flex items-start">
          <div className={`flex-shrink-0 ${styles.icon}`}>
            {getIcon()}
          </div>
          <div className="ml-3 flex-1">
            <div className={`text-sm font-medium ${styles.text}`}>
              {type === 'error' && 'Error'}
              {type === 'warning' && 'Warning'}
              {type === 'info' && 'Information'}
            </div>
            <div className={`mt-1 text-sm ${styles.text}`}>
              {errorMessage}
            </div>
            {showRetry && onRetry && (
              <div className="mt-3">
                <button
                  onClick={handleRetry}
                  className={`text-sm font-medium ${styles.text} hover:underline focus:outline-none`}
                >
                  Try again
                </button>
              </div>
            )}
          </div>
          <div className="ml-4 flex-shrink-0">
            <button
              onClick={handleClose}
              className={`inline-flex ${styles.text} hover:opacity-75 focus:outline-none`}
            >
              <span className="sr-only">Close</span>
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
              </svg>
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

// Toast notification system
export interface ToastNotification {
  id: string
  error: Error | string
  type: 'error' | 'warning' | 'info'
  duration?: number
  showRetry?: boolean
  onRetry?: () => void
}

export function ErrorToastContainer() {
  const [notifications, setNotifications] = useState<ToastNotification[]>([])

  const addNotification = (notification: Omit<ToastNotification, 'id'>) => {
    const id = Date.now().toString()
    setNotifications(prev => [...prev, { ...notification, id }])
  }

  const removeNotification = (id: string) => {
    setNotifications(prev => prev.filter(n => n.id !== id))
  }

  // Expose global function to add notifications
  useEffect(() => {
    (window as any).showErrorNotification = addNotification
    return () => {
      delete (window as any).showErrorNotification
    }
  }, [])

  return (
    <div className="fixed top-4 right-4 z-50 space-y-2">
      {notifications.map((notification, index) => (
        <div
          key={notification.id}
          style={{ transform: `translateY(${index * 10}px)` }}
        >
          <ErrorNotification
            error={notification.error}
            type={notification.type}
            duration={notification.duration}
            showRetry={notification.showRetry}
            onRetry={notification.onRetry}
            onClose={() => removeNotification(notification.id)}
          />
        </div>
      ))}
    </div>
  )
}

// Utility function to show error notifications globally
export const showErrorNotification = (
  error: Error | string,
  options: Partial<Omit<ToastNotification, 'id' | 'error'>> = {}
) => {
  if ((window as any).showErrorNotification) {
    (window as any).showErrorNotification({
      error,
      type: 'error',
      duration: 5000,
      showRetry: false,
      ...options
    })
  }
}