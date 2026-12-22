# ADR 0001 — Monólito modular e limites do Go

**Aceita** · 22 de dezembro de 2026

## Contexto

Uma equipe pequena precisa entregar o fluxo completo e evoluir a aplicação por partes. Mensagens e salas compartilham transações e políticas.

## Decisão

Manter um repositório com backend e frontend. O módulo Go em backend usa o nome github.com/raykavin/echochat. Separar o domínio por capacidade, definir portas no consumidor e compor adapters em internal/app. Usar Chi e pgx nas bordas.

## Alternativas consideradas

Microsserviços exigiriam contratos remotos e operação distribuída neste primeiro ciclo. Uma organização apenas por camada deixaria a propriedade de cada regra ambígua.

## Consequências e validação

O processo tem implantação única. O caso de uso de mensagens pode ser testado sem HTTP. A separação de um serviço exigirá métricas de escala ou necessidade independente de implantação.

[Voltar às decisões](README.md)
