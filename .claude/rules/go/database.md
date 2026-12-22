---
paths:
  - "backend/internal/adapter/outbound/**"
---

# Persistência

Use pgx com parâmetros. Adicione migrations SQL com números crescentes e nomes inequívocos. Preserve a versão aplicada. Mantenha a chave de repetição por sala e autor e serialize somente a sala alterada. Teste transações e concorrência em PostgreSQL real, em esquema descartável.
