# Arquitetura do EchoChat

A primeira entrega atende um espaço de trabalho, em uma instância, com três canais públicos. O frontend e o backend evoluem no mesmo repositório. PostgreSQL é a única dependência de execução além dos dois processos.

```mermaid
flowchart TD
  UI[React] -->|HTTP| V[Vite]
  UI <-->|WebSocket| V
  V --> API[Chi e sessões]
  V <--> WS[Eventos do canal]
  API --> S[Casos de uso de mensagens]
  S -->|Repository| P[Adapter pgx]
  API -->|Directory| P
  P --> DB[(PostgreSQL)]
  S -->|Notifier após commit| H[Hub local]
  H --> WS
```

## Limites atuais

| Caminho em backend | Responsabilidade |
| --- | --- |
| `cmd/api` | Iniciar e encerrar o processo por sinal |
| `internal/app` | Validar configuração, montar dependências e administrar o servidor |
| `internal/modules/messages/domain` | Validar texto e identificador de envio, representar autor e mensagem |
| `internal/modules/messages/application` | Executar envio e paginação, definir portas de armazenamento e notificação |
| `internal/modules/rooms/domain` | Representar canais públicos |
| `internal/adapter/inbound/httpapi` | Rotas, cookie local, conversão JSON, sessão e WebSocket |
| `internal/adapter/outbound/postgres` | Consultas, transações e migrations incorporadas ao executável |
| `internal/realtime` | Distribuir avisos em memória, agrupando os pendentes de cada inscrito |

A porta Directory cobre exclusivamente a sessão de visitante e a lista de salas públicas. Ao introduzir identidade corporativa e participação por canal, extraia as políticas para casos de uso de identity e rooms antes de expor conteúdo privado. O domínio permanece independente de Chi, pgx e React.

## Modelo de dados

```mermaid
erDiagram
  USERS ||--o{ SESSIONS : inicia
  USERS ||--o{ MESSAGES : envia
  ROOMS ||--o{ MESSAGES : recebe
  USERS {
    uuid id PK
    text name
  }
  SESSIONS {
    bytea token_hash PK
    uuid user_id FK
    timestamptz expires_at
  }
  ROOMS {
    text id PK
    text description
    bigint last_sequence
  }
  MESSAGES {
    text room_id PK,FK
    bigint sequence PK
    uuid author_id FK
    uuid client_id
    text body
    timestamptz created_at
  }
```

A [migration inicial](../backend/internal/adapter/outbound/postgres/migrations/001_chat.sql) define as restrições efetivas. A versão aplicada é registrada por nome em echochat_migrations. O código de migração ordena arquivos por nome e usa um lock transacional. Adicione arquivos numerados com três dígitos e teste a atualização em um banco descartável. Nunca edite uma versão já aplicada.

## Fluxo de mensagem

```mermaid
sequenceDiagram
 participant A as Emissor
 participant G as API Go
 participant P as PostgreSQL
 participant B as Outra sessão
 B->>G: Inscreve no canal
 G-->>B: ready
 B->>G: Lê histórico
 A->>G: POST com client_id
 G->>P: Bloqueia a sala e procura a chave
 alt Novo envio
  G->>P: Aloca sequência e grava
  P-->>G: Commit confirmado
  G-->>B: messages.changed
  G-->>A: 201 com mensagem
 else Reenvio igual
  G-->>A: 200 com a mensagem original
 else Texto diferente para a mesma chave
  G-->>A: 409
 end
 B->>G: GET após último cursor
 G-->>B: Página em ordem crescente
```

A emissão do aviso e a resposta HTTP podem chegar em qualquer ordem. O cliente junta páginas por sequência. Depois de uma falha entre commit e aviso, o histórico continua disponível e a sincronização periódica recupera a mensagem.

## Frontend

App mantém a sessão e a sala selecionada. Conversation apresenta mensagens, busca dentro do que já foi carregado e mantém o rascunho durante tentativas de envio. useConversation gerencia conexão, cursor, paginação e reconexão. Ao mudar de sala o React desmonta a conversa anterior. Rascunhos e chaves de repetição pendentes não sobrevivem à troca de canal ou ao recarregamento.

## Limites operacionais

Cada canal serializa os envios sob lock. A difusão atual percorre os inscritos do processo. A tela mantém em memória as páginas carregadas. Não há garantia de entrega de cada aviso, recibo de leitura, funcionamento offline durável ou limpeza periódica de sessões vencidas. Meça concorrência, carga de reconexão e volume de salas antes de definir metas de escala.
