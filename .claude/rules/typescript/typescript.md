---
paths:
  - "frontend/**/*.ts"
  - "frontend/**/*.tsx"
  - "frontend/package*.json"
  - "frontend/bun.lock"
  - "frontend/bunfig.toml"
---

# TypeScript

Mantenha o modo estrito, imports de tipos explícitos, ESLint e um único lockfile em frontend/bun.lock. Use Bun para instalar dependências, executar o Vite e validar o frontend. Ao mudar dependências, atualize o manifesto e o lockfile juntos. Não coloque segredos em variáveis VITE_ ou no bundle.
