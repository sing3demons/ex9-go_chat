import { useState, useCallback } from 'react'
import { errorHandler } from '../lib/errorHandler'

export interface ErrorRecoveryState {
  hasError: boolean
  error: Error | null
  isRecovering: boolean
  recoveryAttempts: number
  maxRecoveryAttempts: number
}

export interface ErrorRecoveryOptions {
  maxAttempts?: number
  autoRecover?: boolean
  recoveryDelay?: number
  onError?: (error: Error) => void
  onRecovery?: () => void
  onMaxAttemptsReached?: () => void
}

export function useErrorRecovery(options: ErrorRecoveryOptions = {}) {
  const {
    maxAttempts = 3,
    autoRecover = false,
    recoveryDelay = 2000,
    onError,
    onRecovery,
    onMaxAttemptsReached
  } = options

  const [state, setState] = useState<ErrorRecoveryState>({
    hasError: false,
    error: null,
    isRecovering: false,
    recoveryAttempts: 0,
    maxRecoveryAttempts: maxAttempts
  })

  const handleError = useCallback((error: Error, context?: any) => {
    console.error('Error caught by useErrorRecovery:', error)
    
    // Log error using error handler
    errorHandler.handleError(error, {
      component: context?.component || 'Unknown',
      action: context?.action || 'unknown',
      ...context
    })

    setState(prev => ({
      ...prev,
      hasError: true,
      error,
      isRecovering: false
    }))

    if (onError) {
      onError(error)
    }

    // Auto-recover if enabled and we haven't exceeded max attempts
    if (autoRecover && state.recoveryAttempts < maxAttempts) {
      setTimeout(() => {
        recover()
      }, recoveryDelay)
    }
  }, [autoRecover, maxAttempts, recoveryDelay, onError, state.recoveryAttempts])

  const recover = useCallback(async () => {
    if (state.recoveryAttempts >= maxAttempts) {
      if (onMaxAttemptsReached) {
        onMaxAttemptsReached()
      }
      return false
    }

    setState(prev => ({
      ...prev,
      isRecovering: true,
      recoveryAttempts: prev.recoveryAttempts + 1
    }))

    try {
      // Simulate recovery process
      await new Promise(resolve => setTimeout(resolve, 1000))

      setState(prev => ({
        ...prev,
        hasError: false,
        error: null,
        isRecovering: false
      }))

      if (onRecovery) {
        onRecovery()
      }

      return true
    } catch (recoveryError) {
      console.error('Recovery failed:', recoveryError)
      
      setState(prev => ({
        ...prev,
        isRecovering: false,
        error: recoveryError instanceof Error ? recoveryError : new Error('Recovery failed')
      }))

      return false
    }
  }, [state.recoveryAttempts, maxAttempts, onRecovery, onMaxAttemptsReached])

  const reset = useCallback(() => {
    setState({
      hasError: false,
      error: null,
      isRecovering: false,
      recoveryAttempts: 0,
      maxRecoveryAttempts: maxAttempts
    })
  }, [maxAttempts])

  const retry = useCallback(async (retryFunction?: () => Promise<void>) => {
    setState(prev => ({ ...prev, isRecovering: true }))

    try {
      if (retryFunction) {
        await retryFunction()
      }
      
      setState(prev => ({
        ...prev,
        hasError: false,
        error: null,
        isRecovering: false,
        recoveryAttempts: 0
      }))

      return true
    } catch (error) {
      handleError(error instanceof Error ? error : new Error('Retry failed'))
      return false
    }
  }, [handleError])

  return {
    ...state,
    handleError,
    recover,
    reset,
    retry,
    canRecover: state.recoveryAttempts < maxAttempts,
    shouldShowError: state.hasError && !state.isRecovering
  }
}

// Specialized hooks for different error types
export function useNetworkErrorRecovery(options: ErrorRecoveryOptions = {}) {
  return useErrorRecovery({
    ...options,
    autoRecover: true,
    recoveryDelay: 3000,
    maxAttempts: 5
  })
}

export function useWebSocketErrorRecovery(options: ErrorRecoveryOptions = {}) {
  return useErrorRecovery({
    ...options,
    autoRecover: true,
    recoveryDelay: 2000,
    maxAttempts: 3
  })
}

export function useUIErrorRecovery(options: ErrorRecoveryOptions = {}) {
  return useErrorRecovery({
    ...options,
    autoRecover: false,
    maxAttempts: 1
  })
}