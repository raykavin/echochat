import { useCallback, useEffect, useRef, useState } from 'react'
import { request } from './api'
import { merge, type Message } from './messages'

export function useConversation(room: string) {
  const path = '/rooms/' + encodeURIComponent(room)
  const [history, setHistory] = useState<Message[]>([])
  const [status, setStatus] = useState<'connecting' | 'online' | 'offline'>(
    'connecting',
  )
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const refreshRef = useRef(() => {})
  const refresh = useCallback(() => refreshRef.current(), [])

  useEffect(() => {
    let active = true,
      syncing = false,
      pending = false,
      latest = 0,
      delay = 500
    let socket: WebSocket | undefined, retry: number | undefined
    async function sync() {
      if (syncing) {
        pending = true
        return
      }
      syncing = true
      try {
        do {
          pending = false
          const page = await request<Message[]>(
            path + '/messages' + (latest ? '?after=' + latest : ''),
          )
          if (!active) return
          if (page.length) {
            latest = page[page.length - 1].sequence
            setHistory((old) => merge(old, page))
            if (page.length === 50) pending = true
          }
          setFailed(false)
          setLoaded(true)
        } while (active && pending)
      } catch {
        if (active) setFailed(true)
      } finally {
        syncing = false
      }
    }
    refreshRef.current = () => void sync()
    function connect() {
      const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
      socket = new WebSocket(
        proto + '//' + location.host + '/api/v1' + path + '/events',
      )
      socket.onmessage = () => {
        if (!active) return
        setStatus('online')
        delay = 500
        void sync()
      }
      socket.onclose = () => {
        if (!active) return
        setStatus('offline')
        retry = window.setTimeout(connect, delay)
        delay = Math.min(15000, delay * 2)
      }
    }
    connect()
    void sync()
    const fallback = window.setInterval(sync, 15000)
    window.addEventListener('online', sync)
    window.addEventListener('focus', sync)
    return () => {
      active = false
      window.clearInterval(fallback)
      window.clearTimeout(retry)
      window.removeEventListener('online', sync)
      window.removeEventListener('focus', sync)
      if (socket) {
        socket.onclose = null
        socket.close()
      }
    }
  }, [path])

  async function older() {
    if (!history.length || loadingOlder) return
    setLoadingOlder(true)
    try {
      const page = await request<Message[]>(
        path + '/messages?before=' + history[0].sequence,
      )
      setHistory((old) => merge(old, page))
    } catch {
      setFailed(true)
    } finally {
      setLoadingOlder(false)
    }
  }
  return { history, status, loaded, failed, loadingOlder, older, refresh }
}
