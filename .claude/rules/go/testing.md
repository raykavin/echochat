---
paths:
  - "backend/**/*.go"
---

# Testes Go

Teste invariantes com testing e serviços com portas pequenas. Casos de banco e WebSocket usam a tag integration e TEST_DATABASE_URL com banco local de testes. Verifique ausência de sessão, corpo inválido, autoria, 409, mensagens concorrentes, cursor e isolamento de sala. Execute com -race.
