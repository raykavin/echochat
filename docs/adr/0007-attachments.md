# ADR 0007 — Arquivos em armazenamento S3 compatível

**Proposta** · 22 de dezembro de 2026

## Contexto

Anexos mudam os requisitos de segurança, custo e retenção. URLs públicas poderiam expor arquivos de salas privadas.

## Decisão

Usar bucket privado compatível com S3. Registrar metadados, tamanho, autor, sala e estado de inspeção no PostgreSQL. Validar tamanho e tipo, manter uploads em quarentena e autorizar cada download antes de emitir um acesso temporário. Limpar objetos órfãos.

## Alternativas consideradas

Guardar conteúdo binário no banco aumenta cópias e manutenção. Armazenar arquivos no disco local dificulta recuperação e distribuição.

## Consequências e validação

Introduz dependências de armazenamento e inspeção apenas quando o módulo for implementado. Antes de aprovar, definir limites, vida útil, cotas, recuperação e comportamento em falha do scanner.

[Voltar às decisões](README.md)
