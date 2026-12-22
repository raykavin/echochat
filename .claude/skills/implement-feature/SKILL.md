---
name: implement-feature
description: Implementar uma mudança de produto no EchoChat com contrato, testes e documentação.
argument-hint: "[funcionalidade]"
---

# Implementar no EchoChat

Pedido do usuário em $ARGUMENTS.

1. Consulte AGENTS.md, docs/roadmap.md, docs/api.md e os ADRs pertinentes. Identifique o estado atual, as áreas afetadas e critérios verificáveis.
2. Especifique a experiência normal, a falha e a autorização necessária para a sala. Em mudanças de mensagem, defina a chave de repetição, a transação e o comportamento após desconexão.
3. Implemente domínio e caso de uso com testes. Ligue apenas as portas necessárias. Versione migrations novas e a representação HTTP ou WebSocket correspondente.
4. Atualize tipos, cliente, estados de carregamento, vazio e erro, teclado e layout responsivo. Use os padrões de src/api.ts e src/useConversation.ts.
5. Atualize os documentos e execute /validate. Resuma os critérios observados e pendências. Não inclua credenciais nem dados de conversas no relatório.
