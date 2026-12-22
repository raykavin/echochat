# ADR 0005 — Salas, acesso e cursores de leitura

**Proposta** · 22 de dezembro de 2026

## Contexto

A primeira entrega possui canais públicos. Conversas privadas, menções e contadores exigem critérios consistentes entre sessões e dispositivos.

## Decisão

Introduzir room_members com chave (room_id, user_id), papel, início de visibilidade e last_read_sequence. Autorizar no caso de uso antes de acesso a dados, assinaturas e downloads. Avançar o cursor de forma monotônica dentro do que é visível. Invalidar inscrições ao revogar participação.

## Alternativas consideradas

Uma linha por usuário e mensagem amplia o volume de escrita. Subtrair o cursor da última sequência ignora exclusões e períodos sem participação.

## Consequências e validação

Recibos detalhados ficam fora da proposta. Definir regras de entrada, saída e reentrada antes da migration. Verificar vazamentos com um não membro e testar corrida de leitura entre dispositivos.

[Voltar às decisões](README.md)
