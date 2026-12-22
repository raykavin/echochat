---
paths:
  - ".devcontainer/**"
  - ".github/**"
  - "Makefile"
  - "compose.yaml"
  - "scripts/**"
---

# Ambiente

Preserve Go 1.27, Bun para o frontend, Node 24 para os hooks e testes do Claude, PostgreSQL 18 e os comandos do README. Não exponha a demonstração na rede. Preserve volumes e configuração Git. Ao alterar infraestrutura, valide Compose, os scripts e os comandos documentados ou relate qual dependência faltou.
