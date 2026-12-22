# ADR 0002 — PostgreSQL, sequência e idempotência

**Aceita** · 22 de dezembro de 2026

## Contexto

O cliente pode repetir um POST quando uma resposta se perde. Ordenação por relógio do dispositivo é insuficiente para recuperar lacunas.

## Decisão

Usar PostgreSQL 18 com migrations SQL embarcadas. Cada envio bloqueia a linha do canal, consulta a chave (room_id, author_id, client_id) e aloca a próxima sequência dentro da mesma transação. Texto igual após normalização recupera a mensagem. Texto diferente na mesma chave retorna 409.

## Alternativas consideradas

UUID isolado não define ordem de commit. Uma sequência global pode ser alocada antes de outra transação e o commit ocorrer depois da leitura do cursor.

## Consequências e validação

Unicidade e ordem por canal são verificáveis. Canais muito ativos concentram espera. Medir contenção antes de rever. O cliente conserva a chave até confirmação enquanto a conversa permanece aberta.

[Voltar às decisões](README.md)
