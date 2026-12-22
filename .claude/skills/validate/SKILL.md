---
name: validate
description: Verificar compilação, lint, testes, integração e interface do EchoChat.
argument-hint: "[backend|frontend|all]"
---

# Validação do EchoChat

Inspecione o diff e o escopo $ARGUMENTS. Execute na raiz.

- Em mudanças gerais, rode `make check`. Para backend isolado, rode `make back-lint back-test back-build`. Para frontend, rode `make front-lint front-typecheck front-test front-build`.
- Em contratos, persistência ou entrega, use `make integration` com PostgreSQL descartável. Reproduza repetição concorrente, cursor exclusivo e acesso sem sessão.
- Em fluxos web, use `make e2e` com as portas 3000 e 8080 livres e PostgreSQL de teste. Verifique em desktop e celular, incluindo foco, textos extensos, reconexão e navegação.
- Ao alterar a orquestração, rode `make ai-test` e, com Claude Code instalado, `make ai-test-cli`. Registre que o provedor é simulado.
- Revise `git diff --check` e o escopo de arquivos novos. Relate o que passou, o que falhou e o que não foi executado, com motivos. Não enfraqueça as verificações.
