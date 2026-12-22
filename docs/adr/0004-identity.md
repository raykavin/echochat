# ADR 0004 — Identidade de produção via Keycloak e BFF

**Aceita para o piloto, implementação pendente** · 22 de dezembro de 2026

## Contexto

A entrada por nome serve para experimentar a interface e não comprova identidade. O produto precisa de autenticação centralizada e revogação.

## Decisão

Usar Authorization Code com PKCE e uma biblioteca OIDC no Go. Validar state, nonce, emissor, audiência e expiração. Vincular contas a issuer e subject. Manter tokens no servidor e uma sessão opaca em cookie HttpOnly e Secure com política SameSite compatível com o callback. Proteger mutações contra CSRF e validar a origem do socket. Separar modos explicitamente e rejeitar fallback automático.

## Alternativas consideradas

Um login próprio duplicaria a gestão de identidade. Entregar tokens à SPA ampliaria o tratamento de credenciais no navegador.

## Consequências e validação

Provisionar cliente, callback e segredos fora do Git. Testar falhas e revogação com um provedor de teste. Hoje existe apenas a demonstração em loopback com ECHOCHAT_DEMO=true. Nunca liberar esse modo como acesso corporativo.

[Voltar às decisões](README.md)
