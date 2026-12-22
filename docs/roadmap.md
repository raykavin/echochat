# Roteiro para o piloto

## Entregue na base

- Sessão local por nome, três canais públicos, histórico paginado, envio idempotente e aviso de atualização.
- Interface responsiva com busca local, tratamento de falhas de envio, recuperação após reconexão e logout.
- Testes Go, PostgreSQL, Node e Playwright, verificações de CI e orientação de trabalho para Claude Code.

## 1. Identidade corporativa

Adicionar um modo OIDC para Keycloak no backend, mantendo o modo demo separado. Mapear o par emissor e subject para um usuário local. Prever desativação e descarte de sessões expiradas. Usar provedor de teste e configuração externa. Validar login, callback inválido, sessão expirada, revogação e logout. Uma falha de configuração em modo corporativo deve interromper a inicialização.

## 2. Isolamento de conversas

Introduzir participação por sala, papéis locais, canais privados e conversas diretas. Definir se novos membros podem ler o passado. Aplicar políticas a listagem, leitura, busca, envio e eventos. Testar com dois membros e uma pessoa de fora, inclusive remoção durante uma conexão. A pessoa de fora não deve obter conteúdo nem metadados privados.

## 3. Experiência diária

Persistir cursor de leitura por pessoa e canal. Entregar contagem de não lidas, menções, notificações, respostas, edição, reações e histórico virtualizado em incrementos. Testar duas abas, mensagens simultâneas e mudanças de visibilidade. Adicionar pesquisa no PostgreSQL com filtros de acesso antes de considerar outro motor.

## 4. Arquivos e operação

Introduzir anexos em armazenamento privado S3 compatível, com limites, inspeção, quarentena, autorização no download e política de retenção. Medir duração do envio, reconexões, erros e saturação do pool. Ensaiar backup e restauração. Definir limites de taxa, TLS, política de logs e volume alvo antes do piloto.

## Critério para liberar o piloto

Autenticação real, autorização por recurso, testes de revogação, TLS, restauração comprovada, monitoramento e revisão de privacidade são pré-requisitos. A equipe deve definir a carga esperada e validar em homologação. Mensagens diretas ou anexos só entram se as respectivas proteções estiverem verificadas.

## Fora do primeiro piloto

Aplicativos nativos, chamadas, federação, criptografia ponta a ponta e importação de históricos exigem decisões próprias. Redis ou outro mecanismo de distribuição entra quando houver mais de uma instância ou medições justificarem a mudança.
