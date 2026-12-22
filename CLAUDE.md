# EchoChat para Claude Code

@AGENTS.md

## Início da sessão

Leia o [roteiro](docs/roadmap.md) e o [índice de ADRs](docs/adr/README.md). Escolha a seção pertinente à tarefa. Trabalhe no escopo solicitado. O projeto já foi inicializado. Preserve o módulo Go, o lockfile `frontend/bun.lock`, a linguagem da interface e os contratos do cliente. Para uma sessão nova, use `git status --short` e `git log -3 --oneline` para confirmar o estado atual.

Use Bun no frontend, inclusive nos worktrees do Vega. Os hooks e testes de orquestração usam Node.js 24. Para atualizar uma instalação existente, reconstrua o Dev Container e execute `make setup` se necessário.

## Comandos

| Comando | Finalidade |
| --- | --- |
| `/implement-feature <tarefa>` | Definir critérios de aceite e entregar uma fatia testável |
| `/validate` | Executar verificações e registrar limitações |
| `/fix-issue <defeito>` | Reproduzir e corrigir com regressão |
| `/review-changes` | Revisar o diff sem editá-lo |
| `/orchestrate pipeline <tarefa>` | Coordenar trabalho com dependências |
| `/orchestrate sessions <tarefa>` | Distribuir entre sessões locais já abertas |
| `/handoff` e `/handoff ler` | Registrar e recuperar contexto local quando solicitado |

## Sessões nomeadas

Os comandos vêm de [devcontainer-go-react](https://github.com/raykavin/devcontainer-go-react). Use `make ai` para uma sessão simples. Para dividir uma tarefa, abra os perfis necessários em terminais próprios, a partir de um checkout com commit. O Claude Code CLI precisa estar instalado e autenticado. A extensão do VS Code é opcional.

| Perfil | Comando | Responsabilidade |
| --- | --- | --- |
| Polaris | `make ai-polaris` | Define contratos, distribui tarefas e integra o resultado |
| Sirius | `make ai-sirius` | Trabalha no backend em worktree separado |
| Vega | `make ai-vega` | Trabalha no frontend em worktree separado |
| Rigel | `make ai-rigel` | Testa os critérios de aceite e as regressões |
| Nash | `make ai-nash` | Revisa o diff integrado e registra achados por gravidade |

Para preparar dependências isoladas, use `make ai-prepare-react` no worktree do frontend ou `AI_PREPARE_REACT_WORKTREE=1 make ai-vega`. Veja o [protocolo de orquestração](.claude/docs/orchestration.md). Os testes locais das ferramentas são `make ai-test` e `make ai-test-cli`. Este último usa Claude Code com um provedor simulado.

## Revisão

Revise diretamente ajustes pequenos. Para alterações substanciais, use a revisão do diff por Nash ou code-reviewer, sem duplicar a mesma revisão. Mudanças em autenticação, acesso e exposição de dados exigem atenção de segurança. Confira a interface quando houver mudanças visuais. Registre limites da validação.

## Primeiro trabalho sugerido

```text
/orchestrate pipeline Leia os ADRs 0004 e 0005 e a etapa 1 de docs/roadmap.md.
Defina o contrato de identidade antes de editar. Implemente sessões BFF com
Keycloak e um provedor OIDC de teste. Preserve a demonstração separada.
Cubra login, expiração, logout e recusa de acesso sem sessão. Atualize a
documentação e execute /validate. Não publique nem faça merge.
```
