export async function request<T>(
  path: string,
  method = 'GET',
  body?: unknown,
): Promise<T> {
  const res = await fetch('/api/v1' + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(10000),
  })
  if (res.status === 401) {
    window.dispatchEvent(new Event('session-ended'))
    throw new Error('Sessão encerrada.')
  }
  if (!res.ok) throw new Error('Falha na solicitação.')
  return res.status === 204 ? (undefined as T) : res.json()
}
