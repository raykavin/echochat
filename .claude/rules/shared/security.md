---
paths:
  - "backend/**"
  - "frontend/**"
  - "*.yaml"
  - ".devcontainer/**"
---

# Acesso e privacidade

O modo demo aceita nomes arbitrários. Restrinja-o ao desenvolvimento local. Para uso corporativo, implemente ADR 0004 e 0005. Aplique autorização ao recurso no servidor antes de revelar conteúdo ou existência de sala privada. Não registre cookies, DSNs, tokens ou texto de mensagens. Use parâmetros SQL, limites de entrada e texto escapado. Verifique revogação e isolamento entre sessões.
