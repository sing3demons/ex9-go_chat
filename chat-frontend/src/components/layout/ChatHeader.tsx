import { useState } from 'react'
import type { Room } from '../../types'
import { ConnectionStatus } from '../ui/ConnectionStatus'
import { ConnectionPanel } from '../ui/ConnectionPanel'

interface ChatHeaderProps {
  room: Room | null
  onlineCount?: number
}

export function ChatHeader({ room, onlineCount = 0 }: ChatHeaderProps) {
  const [showConnectionPanel, setShowConnectionPanel] = useState(false)

  if (!room) {
    return (
      <div className="bg-white border-b border-gray-200 p-4">
        <div className="text-center text-gray-500">
          <div className="flex items-center justify-center space-x-2 mb-2">
            <h3 className="text-lg font-semibold">Welcome to Chat</h3>
            <button
              onClick={() => setShowConnectionPanel(true)}
              className="ml-2"
              title="Connection Status"
            >
              <ConnectionStatus />
            </button>
          </div>
          <p className="text-sm">Select a room to start chatting</p>
        </div>
        
        {showConnectionPanel && (
          <ConnectionPanel onClose={() => setShowConnectionPanel(false)} />
        )}
      </div>
    )
  }

  return (
    <div className="bg-white border-b border-gray-200 p-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-semibold text-gray-900 flex items-center">
            {room.name}
            <button
              onClick={() => setShowConnectionPanel(true)}
              className="ml-2"
              title="Connection Status"
            >
              <ConnectionStatus />
            </button>
            {room.isMuted && (
              <span className="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800">
                Muted
              </span>
            )}
          </h3>
          <p className="text-sm text-gray-500">
            {room.participants.length} member{room.participants.length !== 1 ? 's' : ''}
            {onlineCount > 0 && ` • ${onlineCount} online`}
          </p>
          {room.description && (
            <p className="text-xs text-gray-400 mt-1">{room.description}</p>
          )}
        </div>
        
        <div className="flex items-center space-x-2">
          {/* Room actions can be added here */}
          <button
            className="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
            title="Room Settings"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 5v.01M12 12v.01M12 19v.01M12 6a1 1 0 110-2 1 1 0 010 2zm0 7a1 1 0 110-2 1 1 0 010 2zm0 7a1 1 0 110-2 1 1 0 010 2z" />
            </svg>
          </button>
        </div>
      </div>

      {showConnectionPanel && (
        <ConnectionPanel onClose={() => setShowConnectionPanel(false)} />
      )}
    </div>
  )
}