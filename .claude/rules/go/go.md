---
paths:
  - "backend/**/*.go"
  - "backend/go.*"
---

# Go

Execute Go em backend/. Mantenha as dependências apontando para o domínio. A aplicação define portas pequenas no consumidor. Adapters convertem erros e estruturas externas. Passe context.Context desde a requisição. Faça a composição em internal/app. Preserve o encerramento por sinal e a liberação de conexões. Use gofmt.
