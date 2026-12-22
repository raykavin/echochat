# ADR 0003 — HTTP para dados e WebSocket para avisos

**Aceita** · 22 de dezembro de 2026

## Contexto

Após uma interrupção, o navegador precisa reconstruir o histórico mesmo que um evento tenha se perdido entre o commit e a emissão.

## Decisão

Enviar e ler mensagens por HTTP. Usar coder/websocket para avisos sem conteúdo, após persistir. Agrupar avisos em um canal com capacidade um por inscrição. Ler o histórico depois de ready, após mudanças e periodicamente. Paginar por sequência exclusiva.

## Alternativas consideradas

Enviar toda a mensagem pelo socket duplicaria os caminhos de entrega e reconciliação. Consultas periódicas puras aumentariam a latência percebida.

## Consequências e validação

O histórico é recuperável mesmo quando o socket falha. Há uma consulta extra após cada lote. O hub local atende uma instância. Uma réplica adicional exige rever distribuição e testes de falha.

[Voltar às decisões](README.md)
