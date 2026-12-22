export type User = { id: string; name: string }
export type Room = { id: string; description: string }
export type Message = {
  sequence: number
  room_id: string
  author: User
  created_at: string
  text: string
  client_id: string
}

export function merge(history: Message[], page: Message[]) {
  if (!page.length) return history
  const entries = new Map(history.map((m) => [m.sequence, m]))
  for (const m of page) entries.set(m.sequence, m)
  return Array.from(entries.values()).sort((a, b) => a.sequence - b.sequence)
}

export function draftFor(
  text: string,
  previous?: { client_id: string; text: string },
) {
  const value = text.trim()
  return previous?.text === value
    ? previous
    : { client_id: crypto.randomUUID(), text: value }
}
