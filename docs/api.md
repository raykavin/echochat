# API local v1

Em desenvolvimento, o navegador usa a origem do Vite e o proxy encaminha /api ao Go. A API aceita JSON e deriva o autor do cookie HttpOnly de sessão. Chamadas de navegador devem usar a mesma origem HTTP em localhost ou 127.0.0.1. Não há token em query string. A demonstração permite criar identidades com qualquer nome.

| Método | Caminho | Resultado |
| --- | --- | --- |
| GET | `/healthz` | 200 com status ok |
| GET | `/readyz` | 200 com status ready ou 503 se o banco não responder |
| POST | `/api/v1/session` | 201, usuário e cookie echochat_dev com validade de 8 horas |
| GET | `/api/v1/session` | 200 com id e name da sessão |
| DELETE | `/api/v1/session` | 204, revoga a sessão e expira o cookie |
| GET | `/api/v1/rooms` | Array de canais com id e description |
| GET | `/api/v1/rooms/{room}/messages` | Array com até 50 mensagens em ordem crescente |
| POST | `/api/v1/rooms/{room}/messages` | 201 no primeiro envio ou 200 para reenvio idêntico |
| GET com Upgrade | `/api/v1/rooms/{room}/events` | 101, assinatura WebSocket de um canal |

### Exercício local

Execute com a API ligada. O segundo POST de uma mesma mensagem na mesma sessão deve manter a sequência.

```bash
base=http://127.0.0.1:3000/api/v1
cookie=$(mktemp)
trap 'rm -f "$cookie"' EXIT
curl -fsS -c "$cookie" -H 'Content-Type: application/json' \
  -d '{"name":"Rafa"}' "$base/session"
curl -fsS -b "$cookie" "$base/rooms"
for n in 1 2; do
  curl -fsS -b "$cookie" -H 'Content-Type: application/json' \
    -d '{"text":"Olá, equipe!","client_id":"30ff3aea-03b5-499d-9669-c29dc5025631"}' \
    "$base/rooms/geral/messages"
done
curl -fsS -b "$cookie" "$base/rooms/geral/messages"
curl -fsS -b "$cookie" -X DELETE "$base/session"
```

### Representação de mensagem

```json
{
  "room_id": "geral",
  "sequence": 1,
  "author": {"id": "d2a1770b-5bb8-4e62-8fe5-1bc0d024204a", "name": "Rafa"},
  "client_id": "30ff3aea-03b5-499d-9669-c29dc5025631",
  "text": "Olá, equipe!",
  "created_at": "2026-12-22T17:00:00Z"
}
```

O servidor aceita nomes de 1 a 48 caracteres e mensagens de 1 a 4000 pontos de código após aparar espaços nas extremidades. Use UUID v4 minúsculo. O corpo JSON tem limite de 32 KiB. Campos desconhecidos são recusados. Toda sala da demonstração é pública para quem iniciou sessão.

### Cursor e reconexão

- Sem parâmetros, a consulta retorna a página mais recente. O primeiro item é o mais antigo dessa página.
- `?before=51` devolve até 50 mensagens imediatamente anteriores à sequência 51. `?after=51` devolve as próximas 50. Os limites são exclusivos, positivos e mutuamente excludentes.
- O cliente abre o socket e sincroniza por HTTP ao receber `{"type":"ready"}` ou `{"type":"messages.changed"}`. O socket não recebe comandos de envio. Vários avisos podem ser agrupados.
- Drene páginas completas até uma página parcial. Faça a união pela sequência dentro do canal. Sem cursor, comece pela página mais recente. Para conteúdo anterior, use before.
- O cliente reconecta após 500 ms e dobra a espera até 15 s. Há sincronização a cada 15 s e ao voltar ao foco ou ficar online.

### Erros

O formato é `{"error":"client_id_conflict"}`. HTTP 400 sinaliza JSON, nome, cursor ou mensagem inválida. 401 indica sessão ausente, expirada ou revogada. 403 indica origem recusada. 404 indica canal ou rota inexistente. 409 indica mudança de texto na mesma chave. 415 indica tipo diferente de application/json. Para 500, considere o envio incerto e repita com a mesma chave e o mesmo texto.
