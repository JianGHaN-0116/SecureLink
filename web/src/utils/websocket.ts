import type { WSMessage } from '@/types'

type MessageHandler = (msg: WSMessage) => void

class WSClient {
  private ws: WebSocket | null = null
  private url: string = ''
  private reconnectAttempts = 0
  private maxReconnectAttempts = 10
  private reconnectDelay = 1000
  private pingInterval: ReturnType<typeof setInterval> | null = null
  private handlers: Map<string, Set<MessageHandler>> = new Map()
  private statusHandlers: Set<(connected: boolean) => void> = new Set()

  connect(token: string) {
    // 如果已连接或正在连接中，跳过
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
      return
    }

    const baseUrl = import.meta.env.VITE_WS_URL || ''
    if (baseUrl) {
      this.url = `${baseUrl}/api/v1/ws?token=${token}`
    } else {
      // 根据当前页面协议自动选择 ws:// 或 wss://
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      this.url = `${protocol}//${window.location.host}/api/v1/ws?token=${token}`
    }

    try {
      this.ws = new WebSocket(this.url)
      this.ws.binaryType = 'arraybuffer'

      this.ws.onopen = () => {
        console.log('WebSocket connected')
        this.reconnectAttempts = 0
        this.statusHandlers.forEach(h => h(true))
        this.startPing()
      }

      this.ws.onmessage = (event) => {
        try {
          const msg: WSMessage = JSON.parse(event.data)
          this.dispatch(msg.type, msg)
          this.dispatch('*', msg)
        } catch (err) {
          console.error('Failed to parse WebSocket message:', err)
        }
      }

      this.ws.onclose = (event) => {
        console.log('WebSocket disconnected:', event.code, event.reason)
        this.statusHandlers.forEach(h => h(false))
        this.stopPing()
        this.reconnect()
      }

      this.ws.onerror = (error) => {
        console.error('WebSocket error:', error)
      }
    } catch (err) {
      console.error('Failed to create WebSocket:', err)
      this.reconnect()
    }
  }

  private reconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('Max reconnect attempts reached')
      return
    }

    this.reconnectAttempts++
    const delay = this.reconnectDelay * Math.min(this.reconnectAttempts, 10)
    console.log(`Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`)

    setTimeout(async () => {
      // 先尝试刷新 token（HTTP 401 拦截器已处理自动刷新，
      // 但 WS 不会触发拦截器，需主动刷新）
      let token: string | null = localStorage.getItem('access_token')
      const refreshToken = localStorage.getItem('refresh_token')
      if (refreshToken) {
        try {
          const baseUrl = import.meta.env.VITE_API_BASE_URL || `${window.location.protocol}//${window.location.host}/api/v1`
          const resp = await fetch(`${baseUrl}/auth/refresh`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: refreshToken }),
          })
          if (resp.ok) {
            const data = await resp.json()
            if (data?.data?.access_token) {
              token = data.data.access_token as string
              localStorage.setItem('access_token', token)
              if (data.data.refresh_token) {
                localStorage.setItem('refresh_token', data.data.refresh_token)
              }
            }
          }
        } catch {
          // 刷新失败，使用旧 token 尝试
        }
      }
      if (token) {
        this.connect(token)
      }
    }, delay)
  }

  private startPing() {
    this.pingInterval = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'ping', timestamp: Date.now() }))
      }
    }, 30000)
  }

  private stopPing() {
    if (this.pingInterval) {
      clearInterval(this.pingInterval)
      this.pingInterval = null
    }
  }

  private dispatch(type: string, msg: WSMessage) {
    const handlers = this.handlers.get(type)
    if (handlers) {
      handlers.forEach((handler) => {
        try {
          handler(msg)
        } catch (err) {
          console.error('Message handler error:', err)
        }
      })
    }
  }

  on(type: string, handler: MessageHandler) {
    if (!this.handlers.has(type)) {
      this.handlers.set(type, new Set())
    }
    this.handlers.get(type)!.add(handler)
  }

  off(type: string, handler: MessageHandler) {
    const handlers = this.handlers.get(type)
    if (handlers) {
      handlers.delete(handler)
    }
  }

  send(msg: WSMessage) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(msg))
    } else {
      console.warn('WebSocket not connected, message not sent')
    }
  }

  sendChatMessage(targetId: string, payload: any) {
    this.send({
      type: 'chat_message',
      target_id: targetId,
      payload,
      timestamp: Date.now(),
    })
  }

  sendSignaling(targetId: string, payload: any) {
    this.send({
      type: 'signaling',
      target_id: targetId,
      payload,
      timestamp: Date.now(),
    })
  }

  sendGroupMessage(groupId: string, payload: any) {
    this.send({
      type: 'group_message',
      group_id: groupId,
      payload,
      timestamp: Date.now(),
    })
  }

  setStatusHandler(handler: (connected: boolean) => void) {
    this.statusHandlers.add(handler)
  }

  removeStatusHandler(handler: (connected: boolean) => void) {
    this.statusHandlers.delete(handler)
  }

  disconnect() {
    this.stopPing()
    this.maxReconnectAttempts = 0
    if (this.ws) {
      this.ws.close(1000, 'User disconnect')
      this.ws = null
    }
  }

  get connected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN
  }
}

export const wsClient = new WSClient()
export default wsClient
