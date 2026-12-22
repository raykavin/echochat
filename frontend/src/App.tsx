import { useEffect, useState, type FormEvent } from 'react'
import { ArrowRight, Hash, LogOut, Menu, Radio, X } from 'lucide-react'
import { request } from './api'
import { Conversation } from './Conversation'
import type { User, Room } from './messages'

function Logo() {
  return (
    <div className="logo">
      <img src="/echo.svg" alt="" width="35" />
      EchoChat
    </div>
  )
}

function Welcome({ onLogin }: { onLogin: (user: User) => void }) {
  const [name, setName] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)
  async function enter(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(false)
    try {
      onLogin(await request<User>('/session', 'POST', { name }))
    } catch {
      setError(true)
    } finally {
      setBusy(false)
    }
  }
  return (
    <main className="welcome">
      <section className="cover">
        <Logo />
        <svg
          className="waves"
          aria-hidden="true"
          viewBox="0 0 760 460"
          preserveAspectRatio="none"
        >
          {Array.from({ length: 43 }, (_, i) => (
            <path
              key={i}
              d={`M-10 ${190 + i * 5} C 200 ${450 - i * 6},340 ${-120 + i * 12},510 ${140 + i * 4} S 760 ${310 - i * 5},810 ${100 + i * 2}`}
            />
          ))}
        </svg>
        <div className="headline">
          <span>ESPAÇO DE TRABALHO</span>
          <h1>
            Um lugar para
            <br />a sua equipe.
          </h1>
        </div>
      </section>
      <section className="entrance">
        <form onSubmit={enter}>
          <div className="badge">
            <Radio size={15} /> Ambiente local
          </div>
          <h2>Entrar no EchoChat</h2>
          <p>Escolha como seu nome vai aparecer nas conversas.</p>
          <label htmlFor="name">Seu nome</label>
          <input
            id="name"
            required
            maxLength={48}
            placeholder="Nome ou apelido"
            autoComplete="nickname"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          {error && (
            <p className="error" role="alert">
              Não foi possível entrar. Verifique se a API está disponível e
              tente de novo.
            </p>
          )}
          <button className="primary" disabled={!name.trim() || busy}>
            {busy ? 'Entrando…' : 'Entrar'}
            <ArrowRight size={18} />
          </button>
          <small>Demonstração sem senha. Use somente dados de teste.</small>
        </form>
      </section>
    </main>
  )
}

function Workspace({ user }: { user: User }) {
  const [rooms, setRooms] = useState<Room[]>([])
  const [roomId, setRoomId] = useState('geral')
  const [open, setOpen] = useState(false)
  const [error, setError] = useState('')
  const room = rooms.find((r) => r.id === roomId) ?? rooms[0]
  useEffect(() => {
    request<Room[]>('/rooms')
      .then(setRooms)
      .catch(() => setError('Não foi possível carregar os canais.'))
  }, [])
  async function leave() {
    try {
      await request('/session', 'DELETE')
      window.dispatchEvent(new Event('session-ended'))
    } catch {
      setError('Não foi possível sair.')
    }
  }
  return (
    <main
      className="workspace"
      onKeyDown={(e) => {
        if (e.key === 'Escape') setOpen(false)
      }}
    >
      {open && (
        <button
          className="shade"
          aria-label="Fechar menu"
          onClick={() => setOpen(false)}
        />
      )}
      <aside className={open ? 'visible' : ''}>
        <div className="top">
          <Logo />
          <button
            className="mobile icon"
            onClick={() => setOpen(false)}
            aria-label="Fechar canais"
          >
            <X />
          </button>
        </div>
        <div className="section">Canais</div>
        <nav aria-label="Canais">
          {rooms.map((r) => (
            <button
              key={r.id}
              aria-current={room?.id === r.id ? 'page' : undefined}
              onClick={() => {
                setRoomId(r.id)
                setOpen(false)
              }}
            >
              <Hash size={17} />
              {r.id}
            </button>
          ))}
        </nav>
        <footer>
          <div className="avatar">{Array.from(user.name)[0].toUpperCase()}</div>
          <div className="identity">
            <b>{user.name}</b>
            <small>Perfil local</small>
          </div>
          <button
            className="icon"
            title="Sair"
            onClick={leave}
            aria-label="Sair"
          >
            <LogOut size={18} />
          </button>
        </footer>
      </aside>
      {error ? (
        <div role="alert" className="center">
          {error}
          <button className="text" onClick={() => location.reload()}>
            Recarregar
          </button>
        </div>
      ) : room ? (
        <Conversation
          key={room.id}
          user={user}
          room={room}
          menu={
            <button
              className="mobile icon"
              onClick={() => setOpen(true)}
              aria-label="Abrir canais"
            >
              <Menu />
            </button>
          }
        />
      ) : (
        <div className="center">Carregando canais…</div>
      )}
    </main>
  )
}

export function App() {
  const [user, setUser] = useState<User | null | undefined>()
  useEffect(() => {
    const clear = () => setUser(null)
    window.addEventListener('session-ended', clear)
    request<User>('/session').then(setUser).catch(clear)
    return () => window.removeEventListener('session-ended', clear)
  }, [])
  if (user === undefined) return <div className="center">Abrindo EchoChat…</div>
  return user ? <Workspace user={user} /> : <Welcome onLogin={setUser} />
}
