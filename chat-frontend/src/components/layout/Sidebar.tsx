import { useState } from 'react'
import { useAuth } from '../../contexts/AuthContext'
import type { Room } from '../../types'

interface SidebarProps {
  rooms: Room[]
  currentRoom: Room | null
  onRoomSelect: (room: Room) => void
  onCreateRoom: () => void
}

export function Sidebar({ rooms, currentRoom, onRoomSelect, onCreateRoom }: SidebarProps) {
  const { user, logout } = useAuth()
  const [showCreateRoom, setShowCreateRoom] = useState(false)

  return (
    <div className="w-64 bg-white border-r border-gray-200 flex flex-col">
      {/* Header */}
      <div className="p-4 border-b border-gray-200">
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">Chat Rooms</h2>
          <button
            onClick={() => setShowCreateRoom(!showCreateRoom)}
            className="p-1 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
            title="Create Room"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
            </svg>
          </button>
        </div>
        
        {showCreateRoom && (
          <div className="mt-3">
            <button
              onClick={() => {
                onCreateRoom()
                setShowCreateRoom(false)
              }}
              className="w-full text-left px-3 py-2 text-sm text-blue-600 hover:bg-blue-50 rounded-md"
            >
              + Create New Room
            </button>
          </div>
        )}
      </div>
      
      {/* Room List */}
      <div className="flex-1 overflow-y-auto">
        <div className="p-2">
          {rooms.length === 0 ? (
            <div className="p-4 text-center text-gray-500 text-sm">
              No rooms available
            </div>
          ) : (
            rooms.map((room) => (
              <div
                key={room.id}
                onClick={() => onRoomSelect(room)}
                className={`p-3 rounded-md cursor-pointer transition-colors ${
                  currentRoom?.id === room.id
                    ? 'bg-blue-50 border border-blue-200'
                    : 'hover:bg-gray-50'
                }`}
              >
                <div className="font-medium text-gray-900">{room.name}</div>
                <div className="text-sm text-gray-500">
                  {room.participants.length} member{room.participants.length !== 1 ? 's' : ''}
                  {room.isMuted && (
                    <span className="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800">
                      Muted
                    </span>
                  )}
                </div>
                {room.description && (
                  <div className="text-xs text-gray-400 mt-1 truncate">
                    {room.description}
                  </div>
                )}
              </div>
            ))
          )}
        </div>
      </div>
      
      {/* User Profile */}
      <div className="p-4 border-t border-gray-200">
        <div className="flex items-center space-x-3 mb-3">
          <div className="w-8 h-8 bg-blue-500 rounded-full flex items-center justify-center text-white text-sm font-medium">
            {user?.username.charAt(0).toUpperCase()}
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-gray-900 truncate">
              {user?.username}
            </p>
            <p className="text-xs text-green-500 flex items-center">
              <span className="w-2 h-2 bg-green-500 rounded-full mr-1"></span>
              Online
            </p>
          </div>
        </div>
        
        <div className="space-y-1">
          <button
            onClick={logout}
            className="w-full text-left text-sm text-gray-600 hover:text-gray-900 py-1 px-2 rounded hover:bg-gray-100"
          >
            Sign Out
          </button>
        </div>
      </div>
    </div>
  )
}