# ADR 0008 — Escala e observabilidade progressivas

**Proposta** · 22 de dezembro de 2026

## Contexto

A demonstração executa uma única instância. Ainda faltam dados de tráfego para dimensionar serviços adicionais.

## Decisão

Começar com logs estruturados sem conteúdo das conversas, healthz e readyz. Antes do piloto, instrumentar via OpenTelemetry para métricas de latência, falhas, sockets e filas, exportáveis ao Grafana. Se houver múltiplas instâncias, avaliar Redis Pub/Sub para os avisos e presença efêmera. Preservar PostgreSQL para recuperação.

## Alternativas consideradas

Um broker durável nesta etapa aumentaria componentes em operação. Se eventos acionarem efeitos externos, considerar outbox transacional com consumidores idempotentes em outra decisão.

## Consequências e validação

Definir objetivos de serviço, testes de carga e política de recuperação com a equipe. Hoje não há Redis, coletor nem integrações de telemetria. Medir perda de avisos e tempo de recuperação antes de expandir.

[Voltar às decisões](README.md)
