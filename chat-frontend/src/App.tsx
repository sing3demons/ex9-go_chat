import { AuthProvider } from './contexts/AuthContext'
import { ChatProvider } from './contexts/ChatContext'
import { ProtectedRoute } from './components/auth/ProtectedRoute'
import { AuthPage } from './components/auth/AuthPage'
import { ChatApp } from './components/ChatApp'
import { ErrorBoundary } from './components/error/ErrorBoundary'
import { ErrorToastContainer } from './components/ui/ErrorNotification'

function App() {
  return (
    <ErrorBoundary>
      <AuthProvider>
        <ProtectedRoute fallback={<AuthPage />}>
          <ChatProvider>
            <ChatApp />
          </ChatProvider>
        </ProtectedRoute>
        <ErrorToastContainer />
      </AuthProvider>
    </ErrorBoundary>
  )
}

export default App
