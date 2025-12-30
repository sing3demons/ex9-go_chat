import React, { createContext, useContext, useReducer, useEffect } from 'react'
import type { User, LoginData, RegisterData, AuthContextType } from '../types'
import { apiClient } from '../lib/api'

interface AuthState {
  user: User | null
  token: string | null
  refreshToken: string | null
  isLoading: boolean
  error: string | null
}

type AuthAction =
  | { type: 'AUTH_START' }
  | { type: 'AUTH_SUCCESS'; payload: { user: User; token: string; refreshToken: string } }
  | { type: 'AUTH_ERROR'; payload: string }
  | { type: 'AUTH_LOGOUT' }
  | { type: 'CLEAR_ERROR' }

const initialState: AuthState = {
  user: null,
  token: null,
  refreshToken: null,
  isLoading: false,
  error: null,
}

function authReducer(state: AuthState, action: AuthAction): AuthState {
  switch (action.type) {
    case 'AUTH_START':
      return { ...state, isLoading: true, error: null }
    
    case 'AUTH_SUCCESS':
      return {
        ...state,
        user: action.payload.user,
        token: action.payload.token,
        refreshToken: action.payload.refreshToken,
        isLoading: false,
        error: null,
      }
    
    case 'AUTH_ERROR':
      return {
        ...state,
        isLoading: false,
        error: action.payload,
      }
    
    case 'AUTH_LOGOUT':
      return {
        ...initialState,
      }
    
    case 'CLEAR_ERROR':
      return { ...state, error: null }
    
    default:
      return state
  }
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [state, dispatch] = useReducer(authReducer, initialState)

  // Load auth data from localStorage on mount
  useEffect(() => {
    const token = localStorage.getItem('auth_token')
    const refreshToken = localStorage.getItem('refresh_token')
    const userData = localStorage.getItem('user_data')

    if (token && refreshToken && userData) {
      try {
        const user = JSON.parse(userData)
        apiClient.setToken(token)
        dispatch({
          type: 'AUTH_SUCCESS',
          payload: { user, token, refreshToken },
        })
      } catch (error) {
        // Clear invalid data
        localStorage.removeItem('auth_token')
        localStorage.removeItem('refresh_token')
        localStorage.removeItem('user_data')
      }
    }
  }, [])

  // Save auth data to localStorage when state changes
  useEffect(() => {
    if (state.token && state.refreshToken && state.user) {
      localStorage.setItem('auth_token', state.token)
      localStorage.setItem('refresh_token', state.refreshToken)
      localStorage.setItem('user_data', JSON.stringify(state.user))
      apiClient.setToken(state.token)
    } else {
      localStorage.removeItem('auth_token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user_data')
      apiClient.setToken(null)
    }
  }, [state.token, state.refreshToken, state.user])

  const login = async (loginData: LoginData) => {
    dispatch({ type: 'AUTH_START' })
    
    try {
      const response = await apiClient.login(loginData)
      
      if (response.error) {
        dispatch({ type: 'AUTH_ERROR', payload: response.error })
        return
      }

      if (response.data) {
        dispatch({
          type: 'AUTH_SUCCESS',
          payload: {
            user: response.data.user,
            token: response.data.accessToken,
            refreshToken: response.data.refreshToken,
          },
        })
      }
    } catch (error) {
      dispatch({
        type: 'AUTH_ERROR',
        payload: error instanceof Error ? error.message : 'Login failed',
      })
    }
  }

  const register = async (registerData: RegisterData) => {
    dispatch({ type: 'AUTH_START' })
    
    try {
      const response = await apiClient.register(registerData)
      
      if (response.error) {
        dispatch({ type: 'AUTH_ERROR', payload: response.error })
        return
      }

      if (response.data) {
        dispatch({
          type: 'AUTH_SUCCESS',
          payload: {
            user: response.data.user,
            token: response.data.accessToken,
            refreshToken: response.data.refreshToken,
          },
        })
      }
    } catch (error) {
      dispatch({
        type: 'AUTH_ERROR',
        payload: error instanceof Error ? error.message : 'Registration failed',
      })
    }
  }

  const logout = async () => {
    try {
      // Call logout endpoint if we have a token
      if (state.token) {
        await apiClient.logout()
      }
    } catch (error) {
      console.error('Logout error:', error)
    } finally {
      dispatch({ type: 'AUTH_LOGOUT' })
    }
  }

  const clearError = () => {
    dispatch({ type: 'CLEAR_ERROR' })
  }

  const value: AuthContextType = {
    user: state.user,
    token: state.token,
    login,
    register,
    logout,
    isLoading: state.isLoading,
    error: state.error,
    clearError,
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}