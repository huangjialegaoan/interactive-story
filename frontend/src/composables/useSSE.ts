import { ref, onUnmounted } from 'vue'

export interface SSEEvent {
  type: string
  nodeKey?: string
  data?: any
}

export function useSSE(url: string) {
  const events = ref<SSEEvent[]>([])
  const connected = ref(false)
  const error = ref<string | null>(null)
  const latestEvent = ref<SSEEvent | null>(null)

  let eventSource: EventSource | null = null

  function connect() {
    if (eventSource) {
      eventSource.close()
    }

    eventSource = new EventSource(url)
    connected.value = true
    error.value = null

    eventSource.onmessage = (e) => {
      try {
        const parsed: SSEEvent = JSON.parse(e.data)
        events.value.push(parsed)
        latestEvent.value = parsed
      } catch {
        // ignore parse errors
      }
    }

    eventSource.onerror = () => {
      connected.value = false
      error.value = 'Connection lost'
      eventSource?.close()
    }
  }

  function disconnect() {
    eventSource?.close()
    eventSource = null
    connected.value = false
  }

  function reset() {
    events.value = []
    latestEvent.value = null
    error.value = null
  }

  onUnmounted(disconnect)

  return { events, connected, error, latestEvent, connect, disconnect, reset }
}
