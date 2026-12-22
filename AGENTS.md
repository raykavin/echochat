# EchoChat

Chat web corporativo em desenvolvimento. A entrega atual é uma demonstração local para um único espaço, com canais públicos, nomes livres e histórico persistido. Leia [README](README.md), [arquitetura](docs/architecture.md) e [contrato](docs/api.md). Consulte o [índice das decisões](docs/adr/README.md) antes de alterar limites de módulo ou persistência. O [roteiro](docs/roadmap.md) distingue trabalho entregue e planejado.

## Como trabalhar

- Fale com o mantenedor em português. Use inglês nos nomes de código, rotas, commits e PRs. Preserve a terminologia em português na interface e na documentação.
- Confira `git status --short` e leia o código relevante. Preserve alterações de terceiros. Não envie alterações nem faça merge sem autorização para a ação.
- Mantenha cada entrega executável. Crie módulos à medida que os casos de uso surgirem. Evite pacotes genéricos, abstrações para um único detalhe e infraestrutura sem consumidor.
- Verifique os arquivos de regras relevantes em `.claude/rules/` antes de criar arquivos. Os diretórios `go`, `react`, `typescript` e `shared` contêm as regras de cada área.
- Atualize contrato, tipos, testes e documentação na mesma mudança. Para mudar uma decisão aceita, crie outro ADR e vincule o anterior. Não altere migrations aplicadas.
- Trabalhe com dados de teste. Não inspecione nem versione credenciais, arquivos locais de ambiente, dados reais de conversas ou tokens. Nunca envie chaves ou texto de mensagens em logs.

## Limites

- `backend/` contém o módulo Go `github.com/raykavin/echochat`. Execute comandos Go dentro dele. `cmd/api` inicia o processo. `internal/app` monta as dependências. Os casos de uso em `internal/modules` dependem das portas que consomem. HTTP, PostgreSQL e WebSocket ficam nas bordas.
- `frontend/` usa React 19, TypeScript estrito, Vite e Bun. Instale com `bun install --frozen-lockfile` e preserve `frontend/bun.lock` como único lockfile. Use `src/api.ts` para REST e `src/useConversation.ts` para sincronização. Preserve a ordem por canal e o UUID no reenvio. Mantenha conteúdo de chat como texto.
- O piloto corporativo exige identidade verificada e autorização por sala. Nunca publique o modo de demonstração, seus dados ou sua configuração de banco na rede.

## Verificação

Na raiz, rode `make setup` em clones novos e `make check` após as mudanças. Para ajustes de dados, API ou eventos, rode `make integration` em PostgreSQL de teste. Para alterações da experiência de uso, rode `make e2e` com as portas livres. Veja os pré-requisitos no README. Informe comandos, resultados, limitações e próximos riscos. Não apresente testes simulados como uso de modelos ou serviços reais.
