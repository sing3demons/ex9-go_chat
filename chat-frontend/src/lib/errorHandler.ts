export interface ErrorContext {
  component?: string
  action?: string
  userId?: string
  roomId?: string
  timestamp: Date
  userAgent: string
  url: string
}

export interface ErrorReport {
  error: Error
  context: ErrorContext
  severity: 'low' | 'medium' | 'high' | 'critical'
  category: 'network' | 'auth' | 'websocket' | 'ui' | 'data' | 'unknown'
}

export class ErrorHandler {
  private static instance: ErrorHandler
  private errorQueue: ErrorReport[] = []
  private maxQueueSize = 50
  private isOnline = navigator.onLine

  private constructor() {
    this.setupGlobalErrorHandlers()
    this.setupNetworkListeners()
  }

  static getInstance(): ErrorHandler {
    if (!ErrorHandler.instance) {
      ErrorHandler.instance = new ErrorHandler()
    }
    return ErrorHandler.instance
  }

  private setupGlobalErrorHandlers() {
    // Handle unhandled promise rejections
    window.addEventListener('unhandledrejection', (event) => {
      this.handleError(
        new Error(`Unhandled Promise Rejection: ${event.reason}`),
        {
          component: 'Global',
          action: 'unhandledrejection',
          timestamp: new Date(),
          userAgent: navigator.userAgent,
          url: window.location.href
        },
        'high',
        'unknown'
      )
    })

    // Handle global JavaScript errors
    window.addEventListener('error', (event) => {
      this.handleError(
        new Error(`Global Error: ${event.message} at ${event.filename}:${event.lineno}:${event.colno}`),
        {
          component: 'Global',
          action: 'javascript_error',
          timestamp: new Date(),
          userAgent: navigator.userAgent,
          url: window.location.href
        },
        'high',
        'unknown'
      )
    })
  }

  private setupNetworkListeners() {
    window.addEventListener('online', () => {
      this.isOnline = true
      console.log('Network came back online')
    })

    window.addEventListener('offline', () => {
      this.isOnline = false
      console.log('Network went offline')
    })
  }

  handleError(
    error: Error,
    context: Partial<ErrorContext>,
    severity: ErrorReport['severity'] = 'medium',
    category: ErrorReport['category'] = 'unknown'
  ) {
    const fullContext: ErrorContext = {
      timestamp: new Date(),
      userAgent: navigator.userAgent,
      url: window.location.href,
      ...context
    }

    const errorReport: ErrorReport = {
      error,
      context: fullContext,
      severity,
      category
    }

    // Add to queue
    this.addToQueue(errorReport)

    // Log to console
    this.logError(errorReport)

    // Send to external service if online
    if (this.isOnline && import.meta.env.PROD) {
      this.sendToExternalService(errorReport)
    }

    return errorReport
  }

  private addToQueue(errorReport: ErrorReport) {
    this.errorQueue.push(errorReport)
    
    // Keep queue size manageable
    if (this.errorQueue.length > this.maxQueueSize) {
      this.errorQueue.shift()
    }
  }

  private logError(errorReport: ErrorReport) {
    const { error, context, severity, category } = errorReport

    console.group(`🚨 Error [${severity.toUpperCase()}] - ${category}`)
    console.error('Error:', error.message)
    console.error('Stack:', error.stack)
    console.log('Context:', context)
    console.groupEnd()
  }

  private async sendToExternalService(errorReport: ErrorReport) {
    try {
      // In a real application, you would send this to your error tracking service
      // like Sentry, LogRocket, Bugsnag, etc.
      
      const payload = {
        message: errorReport.error.message,
        stack: errorReport.error.stack,
        context: errorReport.context,
        severity: errorReport.severity,
        category: errorReport.category,
        timestamp: errorReport.context.timestamp.toISOString()
      }

      // Example: Send to your error tracking endpoint
      // await fetch('/api/errors', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify(payload)
      // })

      console.log('Error would be sent to external service:', payload)
    } catch (sendError) {
      console.error('Failed to send error to external service:', sendError)
    }
  }

  // Network error handler
  handleNetworkError(error: Error, context?: Partial<ErrorContext>) {
    return this.handleError(
      error,
      { ...context, action: 'network_request' },
      'medium',
      'network'
    )
  }

  // Authentication error handler
  handleAuthError(error: Error, context?: Partial<ErrorContext>) {
    return this.handleError(
      error,
      { ...context, action: 'authentication' },
      'high',
      'auth'
    )
  }

  // WebSocket error handler
  handleWebSocketError(error: Error, context?: Partial<ErrorContext>) {
    return this.handleError(
      error,
      { ...context, action: 'websocket_operation' },
      'medium',
      'websocket'
    )
  }

  // UI error handler
  handleUIError(error: Error, context?: Partial<ErrorContext>) {
    return this.handleError(
      error,
      { ...context, action: 'ui_interaction' },
      'low',
      'ui'
    )
  }

  // Data error handler
  handleDataError(error: Error, context?: Partial<ErrorContext>) {
    return this.handleError(
      error,
      { ...context, action: 'data_processing' },
      'medium',
      'data'
    )
  }

  // Get error statistics
  getErrorStats() {
    const now = new Date()
    const last24Hours = new Date(now.getTime() - 24 * 60 * 60 * 1000)
    
    const recentErrors = this.errorQueue.filter(
      report => report.context.timestamp > last24Hours
    )

    const stats = {
      total: this.errorQueue.length,
      last24Hours: recentErrors.length,
      bySeverity: {
        low: this.errorQueue.filter(r => r.severity === 'low').length,
        medium: this.errorQueue.filter(r => r.severity === 'medium').length,
        high: this.errorQueue.filter(r => r.severity === 'high').length,
        critical: this.errorQueue.filter(r => r.severity === 'critical').length,
      },
      byCategory: {
        network: this.errorQueue.filter(r => r.category === 'network').length,
        auth: this.errorQueue.filter(r => r.category === 'auth').length,
        websocket: this.errorQueue.filter(r => r.category === 'websocket').length,
        ui: this.errorQueue.filter(r => r.category === 'ui').length,
        data: this.errorQueue.filter(r => r.category === 'data').length,
        unknown: this.errorQueue.filter(r => r.category === 'unknown').length,
      }
    }

    return stats
  }

  // Get recent errors
  getRecentErrors(limit = 10): ErrorReport[] {
    return this.errorQueue
      .slice(-limit)
      .reverse() // Most recent first
  }

  // Clear error queue
  clearErrors() {
    this.errorQueue = []
  }

  // Check if we're experiencing high error rates
  isHighErrorRate(): boolean {
    const now = new Date()
    const last5Minutes = new Date(now.getTime() - 5 * 60 * 1000)
    
    const recentErrors = this.errorQueue.filter(
      report => report.context.timestamp > last5Minutes
    )

    // Consider it high error rate if more than 10 errors in 5 minutes
    return recentErrors.length > 10
  }

  // Get network status
  getNetworkStatus() {
    return {
      isOnline: this.isOnline,
      lastOnlineCheck: new Date()
    }
  }
}

// Create singleton instance
export const errorHandler = ErrorHandler.getInstance()

// Convenience functions
export const handleError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleError(error, context)

export const handleNetworkError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleNetworkError(error, context)

export const handleAuthError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleAuthError(error, context)

export const handleWebSocketError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleWebSocketError(error, context)

export const handleUIError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleUIError(error, context)

export const handleDataError = (error: Error, context: Partial<ErrorContext> = {}) => 
  errorHandler.handleDataError(error, context)