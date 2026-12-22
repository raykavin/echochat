---
paths:
  - "frontend/src/**"
  - "frontend/tests/**"
  - "frontend/e2e/**"
---

# Testes web

Cubra funções puras em tests/*.test.mjs com node:test. Use Playwright em e2e/ para comportamentos integrados. Use seletores por nome acessível. Faça login em contextos distintos e confirme o histórico após reconexão. Não use espera fixa para sincronizar a aplicação.
