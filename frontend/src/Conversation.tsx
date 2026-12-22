import {
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
  type FormEvent,
} from 'react'
import {
  ArrowDown,
  Hash,
  MessageCircle,
  Search,
  SendHorizontal,
  X,
} from 'lucide-react'
import { request } from './api'
import { draftFor, type Room, type User } from './messages'
import { useConversation } from './useConversation'

const clock = new Intl.DateTimeFormat('pt-BR', {
  hour: '2-digit',
  minute: '2-digit',
})
const date = new Intl.DateTimeFormat('pt-BR', {
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

export function Conversation({
  room,
  user,
  menu,
}: {
  room: Room
  user: User
  menu: ReactNode
}) {
  const { history, status, loaded, failed, older, loadingOlder, refresh } =
    useConversation(room.id)
  const [draft, setDraft] = useState('')
  const [retry, setRetry] = useState<ReturnType<typeof draftFor>>()
  const [busy, setBusy] = useState(false)
  const [search, setSearch] = useState<string | null>(null)
  const [scrolled, setScrolled] = useState(false)
  const scroll = useRef<HTMLDivElement>(null)
  const input = useRef<HTMLTextAreaElement>(null)
  const pinned = useRef(true)
  const prev = useRef({ first: 0, height: 0 })
  useLayoutEffect(() => {
    const el = scroll.current
    if (!el || !history.length) return
    const first = history[0].sequence
    if (prev.current.first > first)
      el.scrollTop += el.scrollHeight - prev.current.height
    else if (pinned.current) el.scrollTop = el.scrollHeight
    prev.current = { first, height: el.scrollHeight }
  }, [history, search])
  async function send(e: FormEvent) {
    e.preventDefault()
    if (busy || !draft.trim()) return
    const payload = draftFor(draft, retry)
    setBusy(true)
    try {
      await request('/rooms/' + room.id + '/messages', 'POST', payload)
      setRetry(undefined)
      setDraft('')
      setSearch(null)
      pinned.current = true
      if (scroll.current) scroll.current.scrollTop = scroll.current.scrollHeight
      refresh()
    } catch {
      setRetry(payload)
    } finally {
      setBusy(false)
      input.current?.focus()
    }
  }
  const shown = search
    ? history.filter((m) => m.text.toLowerCase().includes(search.toLowerCase()))
    : history
  return (
    <section className="conversation">
      <header>
        {menu}
        <div className="channel">
          <h1>
            <Hash size={22} />
            {room.id}
          </h1>
          <span>{room.description}</span>
        </div>
        <div className={'connection ' + status} role="status">
          {
            {
              connecting: 'Conectando',
              online: 'Conectado',
              offline: 'Reconectando',
            }[status]
          }
        </div>
        <button
          className="icon"
          aria-label="Buscar nas mensagens carregadas"
          onClick={() => setSearch(search === null ? '' : null)}
        >
          {search === null ? <Search size={19} /> : <X size={19} />}
        </button>
      </header>
      {search !== null && (
        <input
          className="filter"
          aria-label="Buscar nas mensagens carregadas"
          autoFocus
          type="search"
          placeholder="Buscar nas mensagens carregadas"
          value={search}
          onKeyDown={(e) => {
            if (e.key === 'Escape') setSearch(null)
          }}
          onChange={(e) => setSearch(e.target.value)}
        />
      )}
      {failed && (
        <div className="error" role="alert">
          Não foi possível atualizar o histórico.{' '}
          <button className="text" onClick={refresh}>
            Tentar de novo
          </button>
        </div>
      )}
      <div
        ref={scroll}
        className="history"
        onScroll={(e) => {
          const el = e.currentTarget
          pinned.current = el.scrollHeight - el.scrollTop - el.clientHeight < 65
          setScrolled(!pinned.current)
        }}
      >
        {history[0]?.sequence > 1 && (
          <button
            className="text older"
            onClick={older}
            disabled={loadingOlder}
          >
            {loadingOlder ? 'Carregando…' : 'Carregar mensagens anteriores'}
          </button>
        )}
        {!failed && !loaded && (
          <div className="center">Carregando mensagens…</div>
        )}
        {loaded && history.length === 0 && (
          <div className="center empty">
            <div className="bubble">
              <MessageCircle size={36} />
            </div>
            <h2>Boas-vindas ao #{room.id}</h2>
            <p>Envie a primeira mensagem para começar a conversa.</p>
          </div>
        )}
        {search && history.length > 0 && !shown.length && (
          <p className="center">Nenhuma mensagem encontrada.</p>
        )}
        {shown.map((m, i) => {
          const when = new Date(m.created_at)
          const day = date.format(when)
          const mine = m.author.id === user.id
          return (
            <div key={m.sequence}>
              {(!i ||
                date.format(new Date(shown[i - 1].created_at)) !== day) && (
                <div className="day">{day}</div>
              )}
              <article>
                <div className={'avatar ' + (mine ? 'me' : '')}>
                  {Array.from(m.author.name)[0].toUpperCase()}
                </div>
                <div className="message">
                  <div className="meta">
                    <strong>{m.author.name}</strong>
                    {mine && <small>Você</small>}
                    <time dateTime={m.created_at}>{clock.format(when)}</time>
                  </div>
                  <p>{m.text}</p>
                </div>
              </article>
            </div>
          )
        })}
      </div>
      {scrolled && (
        <button
          className="jump"
          onClick={() => {
            if (scroll.current)
              scroll.current.scrollTop = scroll.current.scrollHeight
          }}
        >
          <ArrowDown size={14} /> Ir ao fim
        </button>
      )}
      <form className="compose" onSubmit={send}>
        {retry && (
          <p role="alert" className="error">
            Envio sem confirmação. Reenvie para tentar novamente.
          </p>
        )}
        <div className="editor">
          <textarea
            ref={input}
            aria-label="Mensagem"
            rows={2}
            readOnly={busy}
            value={draft}
            maxLength={4000}
            onChange={(e) => setDraft(e.target.value)}
            placeholder={'Mensagem em #' + room.id}
            onKeyDown={(e) => {
              if (
                e.key === 'Enter' &&
                !e.shiftKey &&
                !e.nativeEvent.isComposing
              ) {
                e.preventDefault()
                e.currentTarget.form?.requestSubmit()
              }
            }}
          />
          <button
            className="primary"
            aria-label="Enviar"
            disabled={busy || !draft.trim()}
          >
            <SendHorizontal size={19} />
          </button>
        </div>
        <small>
          <b>Enter</b> envia · <b>Shift + Enter</b> quebra a linha
        </small>
      </form>
    </section>
  )
}
