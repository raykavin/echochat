# EchoChat

Chat corporativo em Go e React. Esta primeira versão permite entrar com um nome local, conversar nos canais **geral**, **engenharia** e **ideias**, recuperar histórico e buscar nas mensagens já carregadas.

> **Somente para desenvolvimento local.** O modo demo cria um usuário por entrada e aceita qualquer nome. Todos os canais são públicos para os participantes da demonstração. Não exponha o serviço na rede nem use conversas reais. Keycloak, mensagens privadas e anexos estão no [roteiro](docs/roadmap.md).

## Executar no computador

Use Go 1.27, [Bun](https://bun.sh/) 1.5.0, Git, GNU Make, Bash, um compilador C para o detector de corrida e Docker com Compose v2 com suporte a `--wait`. Para os hooks do Claude e a suíte de orquestração incluída em `make check`, instale também Node.js 24. No Linux, execute na raiz do clone.

```bash
git clone https://github.com/raykavin/echochat.git
cd echochat
make start
```

Se você já tem o projeto, execute somente `make start` na raiz. Ele instala as dependências, inicia o PostgreSQL 18 em loopback, compila a API e executa a API e o Vite. O esquema e os três canais são criados na primeira inicialização.

Abra [EchoChat](http://127.0.0.1:8080) em uma janela normal e outra anônima. Entre com nomes diferentes e envie uma mensagem em **geral**. Mude a segunda janela para **ideias** e confira se as conversas estão separadas. Recarregue para verificar a persistência. Duas abas do mesmo perfil compartilham o cookie.

Use Ctrl+C para encerrar os servidores. `make db-stop` para o banco e preserva o volume. Nas próximas execuções, use `make db-up` e `make dev`. O Vite recarrega mudanças da interface. Para recompilar o Go, reinicie `make dev`.

### Dev Container

Use Docker Compose 2.24 ou superior e a extensão Dev Containers do VS Code. O [Compose do Dev Container](.devcontainer/docker-compose.yml) define o workspace e o PostgreSQL 18 do Docker Hub. A imagem de desenvolvimento inclui Go 1.27, Bun 1.5.0, Node.js 24 para as ferramentas do Claude e Fish.

1. Se precisar de ajustes pessoais, copie [.devcontainer/.env.example](.devcontainer/.env.example) para `.devcontainer/.env.local`. Esse arquivo é opcional e fica fora do Git e do contexto de build.
2. Abra a raiz do clone no VS Code e execute **Dev Containers: Reopen in Container**. Para atualizar um contêiner existente, execute **Dev Containers: Rebuild Container**.
3. Aguarde o banco ficar pronto e a conclusão de `make setup`. No terminal do contêiner, em `/workspaces`, execute `make dev`. Abra [EchoChat](http://127.0.0.1:8080).

| Serviço | Acesso no computador | Acesso no workspace |
|---|---|---|
| Frontend | `127.0.0.1:8080` | `127.0.0.1:8080` |
| API | `127.0.0.1:3000` | `127.0.0.1:3000` |
| PostgreSQL | `127.0.0.1:6432` | `postgres:5432` |

O Compose publica as três portas apenas em loopback no host. Ele define `ECHOCHAT_DEVCONTAINER=true` no workspace para que a API e o Vite aceitem o encaminhamento pela rede privada do projeto. Não defina essa variável no host nem conecte outros serviços à rede de demonstração.

O Dev Container preserva os volumes do PostgreSQL e do Claude e usa volumes próprios para Go, dependências do frontend, cache do Bun e dados opcionais do Ruflo. O Compose da raiz continua usando a porta 55433 para o desenvolvimento sem contêiner de trabalho. Os dois modos usam o mesmo projeto e banco. Encerre um antes de iniciar o outro e preserve os volumes.

### Com um banco PostgreSQL local já disponível

```bash
make setup
DATABASE_URL='postgres://localhost:5432/echochat?sslmode=disable' make dev
```

O banco deve existir e o usuário precisa poder criar tabelas. A API aplica migrations pendentes em uma transação na inicialização. Só use um banco local dedicado. Se a porta 55433 estiver ocupada, use um banco existente dessa forma ou altere o mapeamento e as variáveis correspondentes.

| Variável | Uso |
| --- | --- |
| `DATABASE_URL` | URL da aplicação. O Makefile usa o banco local do Compose na porta 55433 por padrão. |
| `TEST_DATABASE_URL` | URL PostgreSQL de testes. O padrão do Makefile é o banco local. A integração cria um esquema temporário. O teste web grava conversas sintéticas no banco escolhido. |
| `ECHOCHAT_DEMO` | Deve ser `true` para iniciar. Os alvos de desenvolvimento definem esse valor apenas no processo local. |
| `CHROMIUM_PATH` | Opcional. Caminho do executável Chromium já instalado para o Playwright. |

## Desenvolvimento

O módulo em [backend/go.mod](backend/go.mod) é `github.com/raykavin/echochat`. Para usar o CLI do Go diretamente, rode `cd backend`. O frontend usa React 19, TypeScript estrito, Vite e Bun. A versão do Bun é definida em [package.json](frontend/package.json). O único lockfile do frontend é [bun.lock](frontend/bun.lock).

Dentro de `frontend/`, use `bun add <pacote>` ou `bun add -d <pacote>` para dependências de desenvolvimento. Versione o manifesto e o lockfile juntos. Use `bun run dev`, `bun test` e `bun run build` para trabalhar diretamente com o frontend. O [ADR 0009](docs/adr/0009-bun.md) detalha a migração.

| Comando na raiz | Resultado |
| --- | --- |
| `make setup` | Baixa módulos e executa `bun install --frozen-lockfile` |
| `make back-run` e `make front-dev` | Servidores separados em 3000 e 8080 |
| `make check` | Formatação, vet, ESLint, tipos, testes unitários, builds e testes da orquestração |
| `make integration` | Testa API, sessão, concorrência e WebSocket com PostgreSQL em esquema isolado |
| `make e2e` | Inicia os servidores e valida duas sessões em Chromium |
| `make ai` | Abre Claude Code se o CLI estiver instalado |

Para os testes integrados, deixe o banco ativo e as portas 3000 e 8080 livres. Instale o navegador uma vez, se necessário.

```bash
make check
make integration
(cd frontend && bun run playwright install --with-deps --only-shell chromium)
make e2e
```

A API responde em [healthz](http://127.0.0.1:3000/healthz) e [readyz](http://127.0.0.1:3000/readyz). Se o chat não abrir, confira a prontidão do banco e se o navegador está em `http://127.0.0.1:8080`. Evite alternar entre localhost e 127.0.0.1 durante uma sessão.

## Documentação

- [Arquitetura e dados](docs/architecture.md)
- [Contrato HTTP e WebSocket](docs/api.md)
- [Decisões de arquitetura](docs/adr/README.md)
- [Roteiro e critérios de aceite](docs/roadmap.md)
- [Claude Code e sessões nomeadas](CLAUDE.md)
- [Instruções compartilhadas](AGENTS.md)
- [Verificações do GitHub Actions](.github/workflows/ci.yml)
