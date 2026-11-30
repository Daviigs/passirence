# Documentação técnica de infraestrutura — Passirence

Documento gerado a partir da análise do estado **atual** do repositório. Não descreve funcionalidades ou tecnologias que não existem no código. Quando a informação não pôde ser determinada pelo projeto, está indicado **Não identificado** ou **Não foi possível determinar**.

Estimativas de CPU, RAM, armazenamento e concorrência estão **explicitamente identificadas como estimativas** com base na arquitetura observada, não em medições de produção.

---

# 1. Visão geral da aplicação

## Objetivo

Sistema de agendamento para a **Barbearia Passirence**: clientes escolhem profissional, serviço e horário; a equipe administra agenda, clientes, profissionais, serviços, bloqueios de horário e configurações da barbearia. Há integração com WhatsApp para confirmação, cancelamento, lembrete e respostas automáticas.

## Problema que resolve

Centraliza o agendamento de uma barbearia (single-tenant) e notifica o cliente por WhatsApp, com painel administrativo e fluxo público de marcação pelo site.

## Tipo da aplicação

Aplicação web **SPA (Angular)** + **duas APIs REST** + **PostgreSQL**. Não é um aplicativo mobile nativo. Não há SSR configurado na aplicação (o front-end é gerado como arquivos estáticos de browser).

## Monolito vs. múltiplos serviços

**Múltiplos serviços no mesmo repositório Git**, sem monorepo tooling (não há `package.json` na raiz, nem Turbo/Nx). Três projetos independentes:

| Pasta | Papel |
|-------|--------|
| `web-passirence/` | Front-end Angular (site público + admin) |
| `api-passirence/` | API principal em Go (domínio de agendamento) |
| `api-whatsapp/` | API Node.js single-tenant para WhatsApp (Baileys) |

O scheduler de lembretes **não** é um worker separado: roda **dentro do processo** da API Go.

## Principais componentes

1. **Site / admin (Angular)** — agendamento pelo cliente e gestão interna.
2. **API Go (`api-passirence`)** — CRUD de clientes, profissionais, serviços, agendamentos, bloqueios e settings; cálculo de disponibilidade; códigos de cancelamento em memória; chamadas HTTP à API WhatsApp; ticker de lembretes a cada 5 minutos.
3. **API WhatsApp (`api-whatsapp`)** — sessão WhatsApp persistida em disco, envio de mensagens, QR Code, auto-reply, lock de instância única.
4. **PostgreSQL** — persistência do domínio (a API WhatsApp **não** usa banco).

Identificação do cliente no site: busca por telefone (`GET /clientes/by-phone`), sem login de usuário. Painel `/admin` **não** possui guard de autenticação no roteador Angular.

---

# 2. Stack tecnológica

Versões: `package.json` / `go.mod` quando só a faixa está no manifesto; **versão instalada** quando existe lockfile.

## Front-end (`web-passirence`)

| Tecnologia | Versão no manifesto | Versão instalada (lock) |
|------------|---------------------|-------------------------|
| Angular (`@angular/core` e pacotes principais) | `^21.2.0` | `21.2.13` |
| Angular CLI | `^21.2.7` | `21.2.11` |
| RxJS | `~7.8.0` | `7.8.2` |
| TypeScript | `~5.9.2` | `5.9.3` |
| Tailwind CSS | `^4.3.0` | `4.3.0` |
| npm (packageManager) | `npm@11.12.1` | — |

Não há React, Vue, Next.js nem biblioteca de UI tipo Material/Bootstrap no `package.json`.

## Back-end

### API de agendamento (`api-passirence`)

| Tecnologia | Versão |
|------------|--------|
| Go | `1.26.3` (`go.mod`) |
| Gin | `v1.12.0` |
| gin-contrib/cors | `v1.7.7` |
| GORM | `v1.31.1` |
| gorm.io/driver/postgres | `v1.6.0` |
| jackc/pgx/v5 | `v5.6.0` |

`go.mongodb.org/mongo-driver` aparece em `go.mod` como dependência **indireta**. **Não há uso de MongoDB no código da aplicação.**

### API WhatsApp (`api-whatsapp`)

| Tecnologia | Manifesto | Lock |
|------------|-----------|------|
| Node.js | `>=20.0.0` (`engines`) | — |
| TypeScript | `^5.8.2` | `5.9.3` |
| Express | `^4.21.2` | `4.22.2` |
| @whiskeysockets/baileys | `6.7.22` (fixo) | `6.7.22` |
| cors | `^2.8.5` | `2.8.6` |
| dotenv | `^16.5.0` | `16.6.1` |
| express-rate-limit | `^7.5.0` | `7.5.1` |
| helmet | `^8.1.0` | `8.2.0` |
| pino | `^9.6.0` | `9.14.0` |
| pino-http | `^10.4.0` | `10.5.0` |
| qrcode | `^1.5.4` | `1.5.4` |
| zod | `^3.24.2` | `3.25.76` |
| tsx (dev) | `^4.19.3` | `4.22.3` |

## Banco de dados

- **PostgreSQL** (driver GORM/pgx).
- **Versão do servidor PostgreSQL:** Não identificado (não há Docker, CI nem documentação da versão do servidor). Porta padrão no DSN: `5432`. Database: `passirence`. Host no código: `localhost`.

## Bibliotecas/frameworks principais

- Front: Angular 21, RxJS, Tailwind 4.
- API Go: Gin, GORM, pgx.
- API WhatsApp: Express, Baileys, Zod, Helmet, Pino.

## Runtime

- Browser (SPA).
- Go 1.26.3 (binário da API).
- Node.js >= 20 para `api-whatsapp`; Angular 21 exige Node `^20.19.0 \|\| ^22.12.0 \|\| >=24.0.0` (engines do pacote `@angular/core` no lock).
- PostgreSQL (processo separado).

## Build tools

- Front: Angular CLI / `@angular/build` (builder `application`), Tailwind CLI, concurrently, PostCSS (`@tailwindcss/postcss`).
- API WhatsApp: `tsc` (TypeScript).
- API Go: toolchain Go (`go.mod`). **Não há Makefile nem scripts de build documentados.**

## Testes

| Projeto | Ferramenta | Comando no projeto |
|---------|------------|-------------------|
| `web-passirence` | Vitest via `ng test` (`@angular/build:unit-test`); jsdom no `package.json` | `npm test` / `ng test` |
| `api-whatsapp` | Vitest `^4.0.8` (lock `4.1.6`), coverage `@vitest/coverage-v8` | `npm test`, `npm run test:watch`, `npm run test:coverage` |
| `api-passirence` | testes `*_test.go` (testing padrão Go) | **comando não documentado** no repositório |

O README do Angular menciona `ng e2e`; **não há framework e2e** no `package.json`.

Vitest no front: `^4.0.8` (lock `4.1.6`).

## Infraestrutura

- **Não há** Dockerfile, docker-compose, Kubernetes, Terraform, Nginx config, systemd units nem pipeline CI no repositório (apenas `web-passirence/.github/copilot-instructions.md`, que não é CI).
- Reverse proxy, HTTPS e domínio: não configurados no código. O texto de auto-reply cita o site `barbeariapassirence.com.br` (string fixa), sem configuração de hospedagem.

## Outros serviços externos

- **WhatsApp** via protocolo Baileys (WebSocket aos servidores WhatsApp).
- `fetchLatestBaileysVersion()` na conexão — depende de rede externa para obter a versão do protocolo.
- **Não encontrados:** e-mail, pagamentos, mapas, CDN, S3, Redis, filas (SQS/Rabbit/etc.), serviços de IA, OAuth, Auth.js/NextAuth.

---

# 3. Arquitetura

## Comunicação

```
Usuário (navegador)
        │  HTTP
        ▼
Front-end Angular
  (dev: ng serve :4200)
  (prod: arquivos estáticos)
        │
        ├──────── HTTP REST ────────► api-passirence :8080
        │                                 │
        │                                 ├─ PostgreSQL :5432
        │                                 │
        │                                 ├─ goroutine: reminder scheduler (5 min)
        │                                 │
        │                                 └─ HTTP REST ──► api-whatsapp :3001
        │                                                       │
        └──────── HTTP REST (admin WhatsApp) ───────────────────┤
                                                                │
                                                                ├─ disco: storage/auth (sessão Baileys)
                                                                ├─ estado em memória (conversas, cache de mensagens)
                                                                └─ WebSocket Baileys ──► servidores WhatsApp
```

- O browser **não** fala com o PostgreSQL.
- O browser **fala diretamente** com as duas APIs (URLs em `src/environments/`; em dev `http://localhost:8080` e `http://localhost:3001`).
- A API Go chama a API WhatsApp por HTTP (`WHATSAPP_API_URL`, padrão `http://localhost:3001`).
- Não há fila, Redis, object storage nem API Gateway no código.

## Diagrama Mermaid (arquitetura real)

```mermaid
flowchart TB
  usuario["Usuário / Admin<br/>navegador"]
  fe["Front-end Angular<br/>SPA estática<br/>dev: :4200"]
  apiGo["api-passirence<br/>Gin REST :8080"]
  sched["Scheduler in-process<br/>lembretes a cada 5 min"]
  pg["PostgreSQL<br/>:5432 db passirence"]
  apiWa["api-whatsapp<br/>Express REST :3001"]
  disk["Disco local<br/>storage/auth"]
  wa["Servidores WhatsApp<br/>protocolo Baileys"]

  usuario --> fe
  fe -->|"HTTP REST localhost:8080"| apiGo
  fe -->|"HTTP REST localhost:3001<br/>status / connect / logout"| apiWa
  apiGo --> pg
  apiGo --- sched
  sched --> pg
  apiGo -->|"HTTP /messages/* e /whatsapp/status"| apiWa
  apiWa --> disk
  apiWa -->|"WebSocket"| wa
```

## Processos necessários em execução (produção)

1. PostgreSQL.
2. Processo da API Go (HTTP + scheduler).
3. **Exatamente um** processo da API WhatsApp (lock de instância em `storage/auth/.instance.lock`).
4. Servidor de arquivos estáticos ou reverse proxy para o front-end (não fornecido pelo projeto).

Não há workers, cache distribuído nem serviço de upload.

---

# 4. Front-end

- **Framework:** Angular (SPA, builder `@angular/build:application`).
- **Versão:** manifesto `^21.2.0`; lock `@angular/core` `21.2.13`; CLI lock `21.2.11`.
- **Desenvolvimento:** `npm start` (package.json) executa Tailwind em watch + `ng serve`. README também documenta `ng serve` em `http://localhost:4200/`.
- **Build de produção:** `npm run build` → Tailwind CLI gera `src/tailwind.output.css` e em seguida `ng build`. README: `ng build`, artefatos em `dist/`.
- **Comando de build:** `npm run build` (e `ng build` no README).
- **Tamanho aproximado:**
  - Fonte `web-passirence/src`: ~852 KB.
  - `web-passirence/public` (favicon + `img/`): ~408 KB.
  - `dist/` existente no workspace: **~6,3 MB** (inclui source maps). Pasta de saída: `dist/web-passirence/browser`.
  - Maior chunk JS observado no dist: ~922 KB. Budget de produção no `angular.json`: aviso 500 kB / erro 1 MB (bundle inicial).
  - `node_modules` local: ~313 MB (apenas desenvolvimento/build, não precisa ir para o servidor de estáticos).
- **Dependências relevantes de runtime no browser:** `@angular/*`, `rxjs`, `tslib`. Tailwind é compilado no build.
- **Node.js em produção?** O resultado do builder `application` é **HTML/JS/CSS estáticos**. **Não é necessário Node.js** só para servir o front, desde que um nginx/Caddy/etc. sirva `dist/web-passirence/browser`. Node **é necessário** para desenvolver e gerar o build. Não há `@angular/ssr` no `package.json` da aplicação (apenas referência transitiva no lock da CLI).
- **Configuração por ambiente:** não há `.env` no front; os valores entram no build por `src/environments/`:
  - `environment.development.ts` (`ng serve`): `apiUrl = 'http://localhost:8080'`, `whatsappApiUrl = 'http://localhost:3001'`
  - `environment.ts` (`ng build`, produção): mesmo domínio do site (`https://barbeariapassirence.com.br`), API Go em `/api` e API WhatsApp em `/whatsapp-api` (o proxy reverso tira o prefixo)
  - `api.config.ts` e `whatsapp-api.config.ts` só repassam esses valores. Trocar host em produção exige rebuild.
- **Comunicação com o back-end:** `HttpClient` (REST). Admin WhatsApp faz **polling HTTP a cada 3 s** enquanto o status é `qr_pending` ou `connecting`.
- **Upload/download de arquivos:** **não existe** (não há `input type="file"`, `FormData` nem endpoints de arquivo).

---

# 5. Back-end

## 5.1 `api-passirence` (API de agendamento)

| Item | Valor encontrado |
|------|------------------|
| Linguagem | Go |
| Framework | Gin `v1.12.0` |
| Runtime | Go `1.26.3` (compilado; não precisa do compilador em produção se o binário for gerado noutro lugar) |
| Comando para executar | **Não documentado** (não há README, Makefile nem scripts). Entrada: `cmd/api/main.go` |
| Comando para build | **Não documentado** |
| Porta | **8080** (`r.Run(":8080")`) |
| Variáveis de ambiente | Ver seção 15. DSN do banco em `DATABASE_URL` |
| Dependências externas | PostgreSQL local; API WhatsApp HTTP (opcionalmente desligável) |
| Quantidade de processos | **1 processo** suficiente. O scheduler vive no mesmo processo (`go scheduler.Run`). Múltiplas instâncias **quebrariam** códigos de cancelamento (memória local) e duplicariam lembretes |
| Processamento assíncrono | Goroutine do scheduler; notificações WhatsApp no fluxo HTTP (chamada HTTP síncrona com timeout, falhas só logadas em confirmação/cancelamento) |
| Jobs/schedulers | Sim: `ReminderScheduler`, intervalo **5 minutos** |
| WebSocket | **Não** nesta API |
| Estado em memória | Códigos de cancelamento (`cancelcode.Store`, TTL 5 minutos). Perdidos no restart |
| Cache | **Não** (sem Redis/memória cache de queries) |
| Upload/download | **Não** |
| CPU pesada | **Não** no sentido de mídia/ML. Há loop de até **60 dias** em `GetAvailableDates`, cada dia com query de bloqueios globais (potencial N+1 de I/O, não CPU intensiva) |
| RAM pesada | Listagens **sem paginação** (`GET /appointments`, `GET /clientes`, etc.). Em barbearia típica o volume é pequeno; o código **não limita** o tamanho do resultado |
| Imagens/vídeos/PDFs | **Não** |
| Operações que podem consumir muita CPU | Cálculo de slots (`BuildAvailabilityCandidates`) é leve. **Não identificado** processamento pesado de CPU |
| Operações que podem consumir muita RAM | Listar todos os agendamentos/clientes sem `LIMIT` |

CORS configurável por `CORS_ORIGINS` (padrão `http://localhost:4200` em development).

## 5.2 `api-whatsapp` (API WhatsApp)

| Item | Valor encontrado |
|------|------------------|
| Linguagem | TypeScript compilado para JS |
| Framework | Express `4.22.2` (lock) |
| Runtime | Node.js `>=20` |
| Comando para executar (dev) | `npm run dev` (`tsx watch src/server.ts`) |
| Comando para build | `npm run build` (`tsc`) |
| Comando produção | `npm start` (`npm run build && node dist/server.js`); README: definir `NODE_ENV=production` |
| Porta | **3001** (default); `HOST` default `0.0.0.0` |
| Variáveis de ambiente | Ver seção 15 |
| Dependências externas | Rede até servidores WhatsApp; `fetchLatestBaileysVersion` na conexão; disco em `AUTH_STATE_PATH` |
| Quantidade de processos | **1**. Segunda instância é bloqueada pelo lock de sessão |
| Processamento assíncrono | Eventos Baileys, reconexão com delay, fila interna de envio (`sendChain`) |
| Jobs/schedulers | Reconexão (`RECONNECT_MAX_ATTEMPTS`, `RECONNECT_DELAY_MS`). Sem cron de lembretes (isso está na API Go) |
| WebSocket | **Sim**, internamente (Baileys ↔ WhatsApp). A API pública para o restante do sistema é **HTTP REST**, não WebSocket |
| Estado em memória | Singleton do socket, QR, status, `conversationStateService` (TTL 6 h), `sentMessageStore` (máx. 512 mensagens) |
| Cache | Cache em memória de chaves Signal (`makeCacheableSignalKeyStore`) e store de mensagens enviadas |
| Upload/download | **Não** de arquivos de usuário. Persistência da **sessão** Baileys em arquivos no disco |
| CPU pesada | Criptografia Signal do Baileys e handshake; geração de QR PNG 256 px (`qrcode`). Não há transcoding de vídeo |
| RAM pesada | Sessão WhatsApp + Node. Estimativa qualitativa: maior consumidor de RAM da stack de aplicação (exceto PostgreSQL em alguns setups) |
| Imagens/vídeos/PDFs | Gera **imagem de QR** (data URL). Mensagens inbound de mídia **não são gravadas**; só extração de texto para auto-reply |
| Operações que podem consumir muita CPU | Handshake/reconexão Baileys; picos de mensagens inbound com auto-reply |
| Operações que podem consumir muita RAM | Processo Node + Baileys (estimativa; sem medição no projeto) |

Body JSON limitado a **1 MB**. Rate limit global (default 100 req / 60 s).

---

# 6. Banco de dados

- **Banco:** PostgreSQL.
- **Versão do servidor:** Não identificado.
- **ORM/driver:** GORM `v1.31.1` + `gorm.io/driver/postgres` `v1.6.0` (pgx v5).
- **DSN:** variável `DATABASE_URL` (obrigatória). Nada de credencial no código.
- **Pool de conexões:** **não configurado** no código (`SetMaxOpenConns` / `SetMaxIdleConns` ausentes). Vale o padrão de `database/sql` (ocioso típico baixo; máximo aberto não limitado explicitamente).
- **Conexão persistente:** sim (pool GORM/sql aberto durante a vida do processo).
- **Quantidade aproximada de conexões simultâneas esperadas:** Não foi possível determinar. Código não define limite. Carga prevista de barbearia single-tenant é baixa (estimativa: poucas conexões ociosas bastam).

## Estrutura aproximada (AutoMigrate)

Oito modelos migrados:

1. `barber_shop_settings`
2. `business_hours`
3. `cliente`
4. `profissional`
5. `servicos` (struct `Servico` sem `TableName()`; nome padrão GORM)
6. `appointments`
7. `appointment_services`
8. `schedule_blocks`

Seed: se não houver settings, cria registro com timezone `America/Sao_Paulo`, `slotInterval` 30, `reminderMinutes` 60.

Migração adicional: normalização de status legados de agendamento (`migrateAppointmentStatuses`). **Não há** pasta `migrations/` SQL nem ferramenta tipo golang-migrate/Flyway.

## Índices relevantes (tags GORM)

- `appointments`: `client_id`, `professional_id`, `date`, `status`, composto `idx_appointments_date_professional` (`date`, `professional_id`).
- `cliente`: `telefone`.
- `schedule_blocks`: `professional_id`, `date`.
- `business_hours`: `barber_shop_settings_id`.
- `appointment_services`: `appointment_id`, `service_id`.

## Queries potencialmente pesadas

- `GET /appointments` e `GET /clientes` **sem LIMIT/OFFSET**.
- `GetAvailableDates`: até 60 iterações, cada uma pode consultar bloqueios globais (I/O repetido).
- `GetClienteByTelefone`: `regexp_replace(telefone, '[^0-9]', '', 'g')` — **função PostgreSQL**; dificulta uso de índice em `telefone`.
- `ListAppointmentsPendingReminder`: todos os `scheduled` futuros com `reminder_sent = false`.

## Volume estimado de dados

**Não foi possível determinar** volume real. Pelo domínio (uma barbearia): ordem de grandeza típica de milhares de linhas ao longo de anos, não milhões. Isso é **estimativa de perfil**, não medição.

## Seeds

Apenas settings padrão (acima). Não há seed de clientes/profissionais.

## SQLite — avaliação para instalação pequena

**O código atual não utiliza SQLite e não há driver SQLite no `go.mod`.** Não é um interruptor de configuração.

Pontos objetivos:

| Fator | Avaliação |
|-------|-----------|
| Volume de dados | Compatível com SQLite numa barbearia pequena (**estimativa**) |
| Concorrência | Um processo Go + scheduler; SQLite em WAL costuma aguentar essa carga baixa |
| SQL específico | `regexp_replace(..., 'g')` em `cliente_repository.go` é **PostgreSQL**. SQLite não executa essa query como está |
| Driver/DSN | Postgres via `DATABASE_URL`; AutoMigrate via `postgres.Open` |
| API WhatsApp | Não usa banco; irrelevante para a escolha |

**Conclusão:** para uma instalação pequena, **o modelo de dados seria pequeno o suficiente para SQLite**, mas **não é recomendado (nem possível) no estado atual do código** sem alteração de driver, DSN e da query `regexp_replace`. Trocar para SQLite exigiria mudança de código, o que está fora do escopo deste documento.

Mesmo hipoteticamente, a API Go + scheduler no mesmo processo e listagens sem paginação ainda funcionariam melhor com o PostgreSQL que o projeto já assume.

---

# 7. Dependências externas

| Nome | Finalidade | Obrigatório | Alternativa local | Tráfego / processamento |
|------|------------|-------------|-------------------|-------------------------|
| PostgreSQL | Persistência do domínio | **Sim** para a API Go | Não no código (SQLite não suportado) | I/O de queries; baixo volume esperado |
| Servidores WhatsApp (via Baileys) | Sessão, QR, envio/recebimento | **Sim** se a integração WhatsApp estiver ligada | Não (é o próprio WhatsApp) | WebSocket persistente + mensagens; criptografia Signal no Node |
| Resolução de versão Baileys (`fetchLatestBaileysVersion`) | Compatibilidade do protocolo na conexão | Na prática **sim** para conectar | Não identificado fallback offline no código analisado | Poucas requisições HTTP na conexão |
| API WhatsApp (`api-whatsapp`) vista pela API Go | Notificações | Opcional: só desliga com `WHATSAPP_API_DISABLED=true` ou `1` | Rodar o serviço localmente (já é o desenho) | HTTP interno; timeout default 5 s |

**Não encontrados:** e-mail, OAuth, pagamentos, mapas, CDN, S3/MinIO, Redis, serviços de IA, bancos gerenciados no código.

A string `barbeariapassirence.com.br` aparece só na mensagem de auto-reply (texto enviado ao cliente), não como serviço de infra.

---

# 8. Armazenamento

| O quê | Onde | Persistente? | Pode crescer sem limite? | Backup? | Espaço |
|-------|------|--------------|---------------------------|---------|--------|
| Dados de negócio | PostgreSQL (`passirence`) | Sim | Sim, com o uso (agendamentos/clientes) | **Sim** (único estado de negócio) | **Estimativa:** dezenas de MB por muitos anos de uma barbearia; **não medido** |
| Sessão WhatsApp | `api-whatsapp/storage/auth/` (ou `AUTH_STATE_PATH`) | Sim (arquivos; gitignored) | Pouco (creds/keys). Perder = novo QR | **Sim**, se quiser evitar re-parear o celular | **Estimativa:** da ordem de KB a poucos MB |
| Lock de instância | `storage/auth/.instance.lock` | Enquanto o processo vive | Não | Não | Bytes |
| Códigos de cancelamento | RAM (API Go) | Não | Limitado pelo número de cancelamentos em 5 min | Não | Negligível |
| Estado auto-reply / human support | RAM (API WhatsApp), TTL 6 h | Não | Um entry por telefone ativo | Não | Negligível |
| Cache de mensagens enviadas | RAM, máx. 512 | Não | Limitado | Não | Pequeno |
| Logs | stdout (Gin, `log`, Pino). Pastas `logs/` estão no `.gitignore`, **sem código gravando arquivo de log** | Só se o operador redirecionar journald/arquivo | Depende da rotação que **não está no projeto** | Opcional | Não identificado |
| Uploads de usuário | Não existem | — | — | — | — |
| Front estático | `dist/web-passirence/browser` após build | Artefato de deploy | Não | Não (rebuild) | ~6,3 MB com maps no dist atual; JS/CSS/img menores sem maps |
| `node_modules` | local de build | Só na máquina de build | — | Não | ~313 MB web + ~136 MB api-whatsapp (observado neste workspace) |

Arquivos temporários de build: `.angular/`, `api-passirence/tmp/`, `dist/` — gitignored.

---

# 9. Recursos computacionais

Valores abaixo são **estimativas qualitativas** com base no tipo de processo (SPA estática, API Go leve, Node+Baileys, PostgreSQL). **Não há APM, load test nem métricas no repositório.**

| Componente | CPU | RAM estimada | Armazenamento | Observações |
|------------|-----|--------------|---------------|-------------|
| Front-end (arquivos estáticos) | Muito baixa no servidor (I/O de nginx) | ~10–30 MB se nginx | ~10 MB artefato | Build Angular **não** deve ser feito no servidor fraco se possível |
| API Go | Baixa (HTTP + ticker 5 min) | **Estimativa** ~20–80 MB | Binário pequeno (MB) | Estado mínimo em RAM |
| API WhatsApp (Node + Baileys) | Média (crypto, WS) | **Estimativa** ~150–400 MB típico; picos maiores possíveis | Sessão MB | Maior custo de CPU da aplicação |
| PostgreSQL | Baixa/média em HDD | **Estimativa** ~100–300 MB idle + cache | Dados + WAL; **estimativa** < 1 GB por muito tempo neste domínio | `shared_buffers` não definido no projeto |
| Workers | N/A | — | — | Não há processo worker separado |
| Cache (Redis etc.) | N/A | — | — | Não existe |
| SO Debian sem GUI | Baixa | **Estimativa** ~200–500 MB | — | Fora do código |

## Cenário A — mínimo

Instalação pequena, poucos usuários, WhatsApp ligado, uma barbearia.

- **CPU:** 1–2 núcleos **modernos** ociosos a maior parte do tempo (**estimativa**). Em CPU 2011 (ver seções 10–11) o mesmo workload fica apertado.
- **RAM:** **estimativa** 1–2 GB em uso conjunto (OS + Postgres + Go + Node + nginx).
- **Armazenamento:** **estimativa** 5–10 GB com folga (SO + Postgres + logs + sessão).
- **Usuários simultâneos:** **estimativa** 1–5 abas (cliente + 1 admin).
- **Requisições:** **Não foi possível determinar** RPS real. Perfil: dezenas a centenas de HTTP/dia + polling 3 s só na tela de QR + 1 tick de lembrete/5 min.

## Cenário B — normal

Uso normal de uma barbearia (agenda do dia, alguns clientes no site, admin aberto).

- **CPU:** 2 núcleos modernos suficientes (**estimativa**).
- **RAM:** **estimativa** 2–4 GB confortáveis.
- **Armazenamento:** **estimativa** 10–20 GB.
- **Usuários simultâneos:** **estimativa** 5–20.
- **Requisições:** picos ao abrir disponibilidade (várias queries) e listagens admin; ainda baixo para um servidor pequeno (**estimativa**).

## Cenário C — maior carga (ainda no perfil da aplicação)

Mais clientes no site no horário de pico, admin com agenda, WhatsApp ativo.

- **CPU:** 2–4 núcleos modernos (**estimativa**); Baileys e Postgres em HDD degradam antes da “falta de features”.
- **RAM:** **estimativa** 4 GB+ para não competir com cache do Postgres.
- **Armazenamento:** 20–40 GB com logs e backups (**estimativa**).
- **Usuários simultâneos:** **estimativa** dezenas (ainda single-tenant).
- **Requisições:** listagens sem paginação e `available-dates` (até ~60 queries) tornam-se o primeiro problema de latência, não milhares de RPS.

**Não inventar RPS exato:** o projeto não define SLOs nem testes de carga.

---

# 10. Gargalos

Hardware de referência: **AMD C-60 (2 cores), 8 GB RAM, HDD 1 TB**.

O AMD C-60 (família Bobcat, ~2011) tem **dois núcleos de baixo clock** (~1,0 GHz). 8 GB de RAM e 1 TB de disco são folgados para o **volume de dados**; o processador e o **HDD** não são.

| Recurso | Avaliação neste hardware |
|---------|---------------------------|
| **CPU** | **Principal gargalo.** Node 20 + criptografia Baileys + Postgres + Go no mesmo dual-core lento. Handshake WhatsApp e rebuild do front seriam particularmente dolorosos. |
| **RAM** | **Não** deve ser o primeiro limite (8 GB). A stack estimada cabe com folga. |
| **Disco / I/O** | HDD: fsync do PostgreSQL e leitura aleatória atrasam `GetAvailableDates` (muitas queries sequenciais) e AutoMigrate na subida. |
| **Banco** | Poucos dados, mas **muitas idas ao disco** em disponibilidade; `regexp_replace` por telefone. Em HDD a latência aparece antes do tamanho da tabela. |
| **Rede** | Dependência do WhatsApp; link doméstico instável derruba a sessão Baileys (reconexão consome CPU). |
| **Concorrência** | Poucos usuários. O que “quebra” primeiro é **latência** (CPU + HDD), não o limite de conexões. Duas instâncias da API WhatsApp **não** sobem (lock). |

**O que ficaria lento ou quebraria primeiro (ordem provável):**

1. **CPU** ao conectar/reconectar WhatsApp e sob polling + queries.
2. **I/O HDD** em `available-dates` / listagens e no Postgres.
3. **Rede WhatsApp** (sessão cai → reconexão pesada no C-60).
4. RAM só se houver vazamento no Node (não medido) ou listagem enorme no futuro.

---

# 11. Compatibilidade com hardware limitado

CPU: AMD C-60 · 2 cores · RAM 8 GB · Disco HDD 1 TB · Debian Server sem GUI.

1. **A aplicação consegue rodar nesse hardware?** **Sim, de forma limitada**, para o perfil de uma barbearia com poucos acessos simultâneos, **desde que o build do Angular/Node não seja feito nessa máquina** (ou se aceite esperas longas). Não há evidência no código de requisito de GPU, AVX-512, etc. Node 20 e Go 1.26 exigem x86-64; o C-60 é 64-bit. **Não foi possível determinar** se binários pré-compilados oficiais de Node 20 ainda suportam essa CPU em 2026 — isso depende do vendor, não deste repositório.

2. **Quais componentes rodam tranquilamente?** Front estático via nginx; API Go (leve); volume de dados no HDD de 1 TB.

3. **Quais seriam problemáticos?** **Node + Baileys**, **PostgreSQL em HDD**, e **compilar** Angular 21 / `node_modules` (~450 MB de deps) neste CPU.

4. **Consumo aproximado de RAM?** **Estimativa:** ~1–2,5 GB com OS + Postgres + Go + Node + nginx. 8 GB são suficientes.

5. **Principal gargalo?** **CPU do C-60**, em seguida **I/O do HDD**.

6. **Quantas instâncias simultâneas?** **Uma** stack completa. A API WhatsApp é single-tenant com lock. A API Go não deve ser replicada (estado de cancelamento em memória + scheduler duplicado). Teoricamente não há ganho em subir 2× a aplicação neste hardware.

7. **O que desativar ou otimizar? (apenas recomendações de operação, sem implementar)**
   - Desligar WhatsApp (`WHATSAPP_API_DISABLED`) se não for usar — alivia o pior processo.
   - Não fazer `ng build` / `npm install` no C-60.
   - Não usar Docker (overhead de I/O no HDD).
   - Evitar abrir a tela de QR com vários polls.
   - Esses itens **não estão** parametrizados como “modo low-end” no código.

8. **Docker?** **Não recomendável neste hardware.** O projeto **não traz** imagens; no C-60 + HDD o overlay e a RAM extra pioram I/O e CPU sem benefício operacional claro para um único host.

9. **SQLite?** **Não no código atual.** Conceitualmente ajudaria (menos processo que Postgres) numa instalação minúscula, mas a query `regexp_replace` e o driver Postgres impedem o uso sem mudança de código.

10. **Maior upgrade?** **CPU** (sair do C-60 para qualquer dual-core moderno) e, em segundo lugar, **SSD** no lugar do HDD. RAM 8 GB já é adequada.

---

# 12. Produção

O projeto **não inclui** playbook de produção. Necessário na prática (documentação, não implementação):

- **Reverse proxy** (nginx/Caddy): TLS, servir `dist/web-passirence/browser`, encaminhar `/` estático e, de preferência, as APIs no mesmo domínio (o build de produção usa os endereços de `src/environments/environment.ts`).
- **HTTPS / domínio:** não configurados. Domínio único `https://barbeariapassirence.com.br`: configure `CORS_ORIGINS` (API Go) e `CORS_ORIGIN` (API WhatsApp) com ele, e o proxy reverso com `/api/` → `:8080/` e `/whatsapp-api/` → `:3001/`.
- **Banco:** PostgreSQL conforme `DATABASE_URL`. Em produção, evite `sslmode=disable` se o banco estiver em outra máquina (ver segurança).
- **Armazenamento:** volume persistente para Postgres e para `storage/auth`.
- **Backup:** dump Postgres + cópia da pasta de sessão WhatsApp (ou aceitar novo QR após restore).
- **Logs:** stdout; integrar journald/filebeat **fora** do repo.
- **Monitoramento:** não há. `/health` existe só na API WhatsApp.
- **Firewall:** APIs escutam em todas as interfaces (`:8080`, `0.0.0.0:3001`) **sem autenticação** na API Go e com API key **opcional** no WhatsApp. Não expor 8080/3001/5432 na internet.
- **SSH:** padrão de servidor; não definido no projeto.
- **Variáveis de ambiente / secrets:** ver seções 15–16.

---

# 13. Docker

Verificação no repositório:

- Dockerfile: **não existe**
- docker-compose: **não existe**
- Imagens / `.dockerignore`: **não existem**

**Não foi criado nenhum arquivo Docker nesta tarefa.**

Containerização futura (apenas descrição): um container (ou binário) para a API Go, um para Node `api-whatsapp` com volume em `storage/auth`, um para Postgres, e nginx servindo o `dist` do Angular. A API WhatsApp **não** deve ter réplicas. Rede interna entre Go → WhatsApp → Postgres. Builds do front podem ser multi-stage. No hardware C-60, preferir binários nativos a Docker.

---

# 14. Comandos

Somente comandos **presentes** em `package.json` ou README. A API Go **não documenta** comandos.

## `web-passirence`

```bash
npm start          # tailwind --watch + ng serve
npm run build      # tailwind + ng build
npm run watch      # ng build --watch --configuration development
npm test           # ng test
ng serve           # README
ng build           # README
ng test            # README
ng e2e             # README; e2e não está no package.json
```

Instalação: **não escrita** no README do front; o projeto usa npm (`package-lock.json`, `"packageManager": "npm@11.12.1"`).

## `api-whatsapp` (README + package.json)

```bash
cp .env.example .env
npm install
npm run dev
npm run build
npm start
npm run typecheck
npm test
npm run test:watch
npm run test:coverage
```

## `api-passirence`

**Nenhum comando de install/dev/test/build/produção encontrado** no repositório. Ponto de entrada: `cmd/api/main.go`. Existem arquivos `*_test.go`.

---

# 15. Variáveis de ambiente

Valores secretos omitidos (`***`). Defaults citados vêm de `.env.example` ou do código.

## `api-whatsapp` (`.env.example` + `src/config/env.ts`)

| Variável | Função |
|----------|--------|
| `NODE_ENV=***` | `development` \| `production` \| `test`. Afeta nível do Pino e `pino-http` |
| `PORT=***` | Porta HTTP (default 3001) |
| `HOST=***` | Bind (default `0.0.0.0`) |
| `CORS_ORIGIN=***` | Origens CORS, lista separada por vírgula. Vazio: `http://localhost:4200` em development. Em production é obrigatória e `*` é recusado |
| `RATE_LIMIT_WINDOW_MS=***` | Janela do rate limit (default 60000) |
| `RATE_LIMIT_MAX=***` | Máximo de req na janela (default 100) |
| `API_KEY=***` | Se definida, exige header `X-API-Key`. Opcional |
| `AUTH_STATE_PATH=***` | Pasta da sessão Baileys (default `storage/auth`) |
| `RECONNECT_MAX_ATTEMPTS=***` | Tentativas de reconexão (default 10) |
| `RECONNECT_DELAY_MS=***` | Delay entre tentativas (default 3000) |

## `api-passirence` (`.env.example` + `internal/config/app.go` e `internal/config/whatsapp.go`)

A API lê `api-passirence/.env` na partida (godotenv); variáveis já definidas no ambiente têm prioridade.

| Variável | Função |
|----------|--------|
| `APP_ENV=***` | `development` (padrão) ou `production` |
| `PORT=***` | Porta HTTP (default 8080) |
| `DATABASE_URL=***` | Conexão com o PostgreSQL. **Obrigatória**, sem padrão no código |
| `CORS_ORIGINS=***` | Origens CORS separadas por vírgula. Default `http://localhost:4200` só em development; obrigatória em production; `*` recusado |
| `WHATSAPP_API_URL=***` | Base URL da API WhatsApp. Se ausente, usa `http://localhost:3001` em development; em production a integração fica desligada |
| `WHATSAPP_API_TIMEOUT=***` | Timeout em segundos (default 5) |
| `WHATSAPP_API_KEY=***` | Enviado como `X-API-Key` se preenchido |
| `WHATSAPP_API_DISABLED=***` | `true` ou `1` desliga a integração |

## Front-end

Sem variáveis de ambiente em runtime: os endereços vêm de `src/environments/` no build. `environment.development.ts` (usado no `ng serve`) aponta para `localhost:8080` e `localhost:3001`; `environment.ts` (build de produção) usa `/api` e `/whatsapp-api` no domínio `https://barbeariapassirence.com.br`.

---

# 16. Segurança

Documentação apenas; nada foi alterado.

- **Autenticação de usuário:** **não implementada** na API Go nem no Angular (`/admin` sem `CanActivate`). Cliente é identificado por **telefone**.
- **Autorização:** **não há** papéis/ACL. Qualquer cliente HTTP que alcançar a API pode CRUD.
- **API WhatsApp:** `API_KEY` opcional; se vazia, os endpoints ficam abertos. Helmet ligado. Rate limit ligado.
- **CORS:** Go: `CORS_ORIGINS`, com credentials (`*` recusado). WhatsApp: `CORS_ORIGIN`, obrigatório e sem `*` em produção.
- **Rate limiting:** só na API WhatsApp. API Go: **não**.
- **Secrets:** DSN Postgres via `DATABASE_URL`; `API_KEY` / `WHATSAPP_API_KEY` via env. Front tem `whatsappApiKey` vazio no environment (iria para o bundle se preenchido).
- **Exposição de endpoints:** REST completo de negócio sem auth; `GET /health` e WhatsApp connect/logout. Bind `0.0.0.0` na API WhatsApp.
- **Uploads:** não há.
- **Validações:** Zod nos bodies de mensagem WhatsApp; validações de domínio na API Go (datas, status, etc.). Alguns handlers de cliente/profissional ainda devolvem `err.Error()` cru em JSON.
- **Pontos de atenção:** painel admin público no roteador; CORS de produção inexistente; `sslmode=disable`; sessão WhatsApp em disco (equivalente a estar logado no WhatsApp Web); códigos de cancelamento só em RAM (4 dígitos, TTL 5 min); auto-reply responde a todo chat privado até comando `ATENDENTE`.

---

# 17. Conclusão de infraestrutura

**Para hospedar esta aplicação, eu recomendaria no mínimo:**

- **CPU:** 2 núcleos **x86-64 modernos** (não um C-60 de 2011).
- **RAM:** 4 GB (**estimativa** confortável para OS + Postgres + Go + Node + nginx).
- **Armazenamento:** 20 GB **SSD** (**estimativa**; o domínio não precisa de 1 TB).
- **Sistema operacional:** Debian Server sem interface gráfica.
- **Banco:** PostgreSQL (único suportado pelo código), no mesmo host ou local, com backup de dump.
- **Infraestrutura:** nginx (HTTPS + estáticos + proxy), **um** processo `api-passirence`, **um** processo `api-whatsapp`, PostgreSQL, firewall bloqueando 5432/8080/3001 no WAN, secrets fora do código (via variáveis de ambiente), volume persistente para `storage/auth`. Sem Docker obrigatório. Sem Redis/fila.

**Para hospedar esta aplicação no notebook AMD C-60 + 8 GB + 1 TB:**

- **Viabilidade: Limitada**
- **CPU:** insuficiente para folga; WhatsApp/Baileys e builds Node são o pior caso.
- **RAM:** adequada (8 GB).
- **Disco:** capacidade excelente; **HDD** prejudica Postgres e builds.
- **Banco:** PostgreSQL cabe; latência de disco será sentida nas queries de disponibilidade.
- **Número estimado de instâncias:** **1** stack; não replicar.
- **Principais limitações:** CPU antiga, I/O HDD, ausência de auth, um único processo WhatsApp, estado volátil de cancelamento.

---

# 18. Resumo executivo

Passirence é um sistema **single-tenant** de agendamento de barbearia: SPA Angular 21, API Go (Gin + GORM) e API Node 20 (Baileys/WhatsApp), com **PostgreSQL** obrigatório no código atual. Não há Docker, CI, Redis, filas, uploads nem autenticação de usuários. O front e o DSN do banco estão **hardcoded para localhost**; produção na internet exige reverse proxy/rebuild e correção de CORS. A carga é a de uma barbearia, não a de um SaaS massivo: RAM de 8 GB sobra; o que falta num home server C-60 é **CPU** e **SSD**. WhatsApp é o processo mais pesado e deve existir **uma** instância. SQLite não é suportado (query PostgreSQL + driver). **Estimativa:** o conjunto cabe em ~2–4 GB de RAM e dezenas de GB de disco; num AMD C-60 + HDD a hospedagem é **viável só para poucos usuários simultâneos**, com latência e reconexões WhatsApp como principais riscos — classificação **Limitada**, não inviável nem confortável.
)
