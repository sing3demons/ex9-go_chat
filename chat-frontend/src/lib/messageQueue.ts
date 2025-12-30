export interface QueuedMessage {
  id: string
  roomId: string
  content: string
  timestamp: Date
  attempts: number
  maxAttempts: number
  status: 'pending' | 'sending' | 'sent' | 'failed'
  lastAttempt?: Date
  error?: string
}

export type MessageDeliveryStatus = 'pending' | 'sending' | 'sent' | 'failed'

export class MessageQueue {
  private queue: Map<string, QueuedMessage> = new Map()
  private retryTimer: number | null = null
  private retryDelay = 2000 // 2 seconds
  private maxRetryDelay = 30000 // 30 seconds
  private isProcessing = false
  private eventHandlers: Map<string, ((message: QueuedMessage) => void)[]> = new Map()

  private sendFunction: (roomId: string, content: string) => Promise<boolean>
  private maxAttempts: number

  constructor(
    sendFunction: (roomId: string, content: string) => Promise<boolean>,
    maxAttempts = 3
  ) {
    this.sendFunction = sendFunction
    this.maxAttempts = maxAttempts
  }

  // Add a message to the queue
  enqueue(roomId: string, content: string): string {
    const messageId = this.generateMessageId()
    const queuedMessage: QueuedMessage = {
      id: messageId,
      roomId,
      content,
      timestamp: new Date(),
      attempts: 0,
      maxAttempts: this.maxAttempts,
      status: 'pending'
    }

    this.queue.set(messageId, queuedMessage)
    this.emit('message_queued', queuedMessage)
    
    // Start processing if not already processing
    if (!this.isProcessing) {
      this.processQueue()
    }

    return messageId
  }

  // Process the message queue
  private async processQueue() {
    if (this.isProcessing) return
    
    this.isProcessing = true
    const pendingMessages = Array.from(this.queue.values())
      .filter(msg => msg.status === 'pending' || msg.status === 'failed')
      .sort((a, b) => a.timestamp.getTime() - b.timestamp.getTime())

    for (const message of pendingMessages) {
      await this.processMessage(message)
    }

    this.isProcessing = false

    // Schedule retry for failed messages
    this.scheduleRetry()
  }

  private async processMessage(message: QueuedMessage) {
    if (message.attempts >= message.maxAttempts) {
      message.status = 'failed'
      message.error = 'Max retry attempts exceeded'
      this.emit('message_failed', message)
      return
    }

    message.status = 'sending'
    message.attempts++
    message.lastAttempt = new Date()
    this.emit('message_sending', message)

    try {
      const success = await this.sendFunction(message.roomId, message.content)
      
      if (success) {
        message.status = 'sent'
        this.emit('message_sent', message)
        // Remove from queue after successful delivery
        setTimeout(() => {
          this.queue.delete(message.id)
        }, 5000) // Keep for 5 seconds for status display
      } else {
        message.status = 'failed'
        message.error = 'Send function returned false'
        this.emit('message_retry', message)
      }
    } catch (error) {
      message.status = 'failed'
      message.error = error instanceof Error ? error.message : 'Unknown error'
      this.emit('message_retry', message)
    }
  }

  private scheduleRetry() {
    if (this.retryTimer) {
      clearTimeout(this.retryTimer)
    }

    const failedMessages = Array.from(this.queue.values())
      .filter(msg => msg.status === 'failed' && msg.attempts < msg.maxAttempts)

    if (failedMessages.length === 0) return

    // Calculate delay based on attempts (exponential backoff)
    const maxAttempts = Math.max(...failedMessages.map(msg => msg.attempts))
    const delay = Math.min(
      this.retryDelay * Math.pow(2, maxAttempts - 1),
      this.maxRetryDelay
    )

    console.log(`Scheduling retry in ${delay}ms for ${failedMessages.length} messages`)

    this.retryTimer = setTimeout(() => {
      this.processQueue()
    }, delay) as unknown as number
  }

  // Get message status
  getMessageStatus(messageId: string): QueuedMessage | null {
    return this.queue.get(messageId) || null
  }

  // Get all messages with their status
  getAllMessages(): QueuedMessage[] {
    return Array.from(this.queue.values())
  }

  // Get messages by status
  getMessagesByStatus(status: MessageDeliveryStatus): QueuedMessage[] {
    return Array.from(this.queue.values()).filter(msg => msg.status === status)
  }

  // Retry a specific message
  retryMessage(messageId: string): boolean {
    const message = this.queue.get(messageId)
    if (!message || message.status === 'sent') return false

    message.status = 'pending'
    message.error = undefined
    this.processQueue()
    return true
  }

  // Retry all failed messages
  retryAllFailed(): number {
    const failedMessages = this.getMessagesByStatus('failed')
    failedMessages.forEach(msg => {
      msg.status = 'pending'
      msg.error = undefined
    })
    
    if (failedMessages.length > 0) {
      this.processQueue()
    }
    
    return failedMessages.length
  }

  // Remove a message from the queue
  removeMessage(messageId: string): boolean {
    return this.queue.delete(messageId)
  }

  // Clear all messages
  clear() {
    this.queue.clear()
    if (this.retryTimer) {
      clearTimeout(this.retryTimer)
      this.retryTimer = null
    }
    this.isProcessing = false
  }

  // Event handling
  on(event: string, handler: (message: QueuedMessage) => void) {
    if (!this.eventHandlers.has(event)) {
      this.eventHandlers.set(event, [])
    }
    this.eventHandlers.get(event)!.push(handler)
  }

  off(event: string, handler: (message: QueuedMessage) => void) {
    const handlers = this.eventHandlers.get(event)
    if (handlers) {
      const index = handlers.indexOf(handler)
      if (index > -1) {
        handlers.splice(index, 1)
      }
    }
  }

  private emit(event: string, message: QueuedMessage) {
    const handlers = this.eventHandlers.get(event)
    if (handlers) {
      handlers.forEach(handler => handler(message))
    }
  }

  private generateMessageId(): string {
    return `msg_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
  }

  // Get queue statistics
  getStats() {
    const messages = Array.from(this.queue.values())
    return {
      total: messages.length,
      pending: messages.filter(m => m.status === 'pending').length,
      sending: messages.filter(m => m.status === 'sending').length,
      sent: messages.filter(m => m.status === 'sent').length,
      failed: messages.filter(m => m.status === 'failed').length,
    }
  }

  // Cleanup
  destroy() {
    this.clear()
    this.eventHandlers.clear()
  }
}