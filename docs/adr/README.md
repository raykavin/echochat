# Decisões de arquitetura

As decisões aceitas orientam o projeto. Propostas descrevem uma opção em análise. O estado executável está no [roteiro](../roadmap.md).

| ADR | Decisão | Estado |
| --- | --- | --- |
| [0001](0001-monolito.md) | Monólito modular e limites do Go | Aceita |
| [0002](0002-postgres.md) | PostgreSQL, sequência e idempotência | Aceita |
| [0003](0003-realtime.md) | HTTP para dados e WebSocket para avisos | Aceita |
| [0004](0004-identity.md) | Identidade de produção via Keycloak e BFF | Aceita para o piloto, implementação pendente |
| [0005](0005-membership.md) | Salas, acesso e cursores de leitura | Proposta |
| [0006](0006-web.md) | Cliente React e TypeScript | Alterada em parte pelo [ADR 0009](0009-bun.md) |
| [0007](0007-attachments.md) | Arquivos em armazenamento S3 compatível | Proposta |
| [0008](0008-operacao.md) | Escala e observabilidade progressivas | Proposta |
| [0009](0009-bun.md) | Bun no frontend | Aceita |

Para registrar uma decisão, siga a numeração, indique data, estado, contexto, decisão, alternativas, consequências e validação. Ao substituir uma decisão aceita, vincule os dois documentos. Mantenha o índice atualizado.
