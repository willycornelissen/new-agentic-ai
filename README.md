# new-agentic-ai

CLI em Go para criar novos projetos já preparados para desenvolvimento assistido por IA com o **Elephant-Goldfish Model (EGM)** do Google, configurados para o **Google Antigravity** como harness e inicializados com repositório Git.

## Requisitos

- Go 1.23+
- Git
- Google Antigravity CLI (`agy`) para executar os fluxos e validar o plugin EGM (opcional na geração, recomendado no uso)

## Build e Instalação (Como gerar o executável)

O projeto utiliza apenas a biblioteca padrão do Go e embarca todos os templates e o plugin EGM no próprio binário (via `go:embed`), não exigindo dependências externas em tempo de execução além do `git`.

### 1. Gerar o executável localmente

Na raiz do repositório, execute:

```sh
go build -o new-agentic-ai .
```

Isso gera o binário autocontido `./new-agentic-ai` no diretório atual.

Para definir uma versão customizada no binário (sobrescrevendo `cli.Version`, cujo padrão é `0.1.0`):

```sh
go build -ldflags "-X new-agentic-ai/internal/cli.Version=1.0.0" -o new-agentic-ai .
```

### 2. Compilação cruzada (Linux, macOS e Windows)

```sh
# Linux (amd64)
GOOS=linux GOARCH=amd64 go build -o dist/new-agentic-ai-linux-amd64 .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o dist/new-agentic-ai-darwin-arm64 .

# Windows (amd64)
GOOS=windows GOARCH=amd64 go build -o dist/new-agentic-ai.exe .
```

### 3. Instalar globalmente no `PATH`

Para instalar diretamente em `$(go env GOPATH)/bin` (garanta que esse diretório esteja no seu `PATH`):

```sh
go install .
```

Ou copie o executável compilado para um diretório já presente no `PATH` (por exemplo `~/.local/bin` ou `/usr/local/bin`):

```sh
install -m 0755 new-agentic-ai ~/.local/bin/new-agentic-ai
```

### 4. Validar o executável gerado

```sh
./new-agentic-ai --version
./new-agentic-ai --help
```

## Uso

```sh
new-agentic-ai [flags] <project-name>
```

### Flags

- `-d, --dir string`: diretório pai onde a nova pasta será criada (padrão `.`)
- `--description string`: descrição curta do projeto para `README.md` e `AGENTS.md`
- `--branch string`: branch inicial do repositório Git (padrão `main`)
- `--no-git-commit`: inicializa o repositório Git sem criar o commit inicial
- `-v, --version`: exibe a versão da CLI
- `-h, --help`: exibe a ajuda

### Exemplo

```sh
./new-agentic-ai --description "API de pagamentos" pagamentos-api
cd pagamentos-api
agy plugin validate --strict .agents/plugins/egm
agy
```

## O que é gerado

- **Google EGM completo em `.agents/plugins/egm/`**: todas as 8 skills (`egm-brainstorm`, `egm-draft`, `egm-review`, `egm-review-loop`, `egm-resolve`, `egm-bootstrap`, `egm-drift-report`, `egm-lite`), 10 personas Goldfish/orquestração em `agents/`, padrões documentais em `resources/document_standards/` e instruções de execução.
- **Harness Google Antigravity**:
  - `AGENTS.md` (regras de engenharia, fluxo spec-first, qualidade, segurança e verificação)
  - `GEMINI.md` (instruções específicas do Antigravity, delegação direta de subagentes e higiene de contexto)
  - `.agents/skills/<slug>-elephant/SKILL.md` (skill de contexto do projeto para o Elephant)
  - `.agents/hooks.json` e `.agents/scripts/check-design-gate.sh` (hook inicial de segurança `PreToolUse`, desabilitado por padrão)
- **Estrutura de Design e Decisões**:
  - `docs/designs/SITEMAP.md` e `docs/designs/TEMPLATE.md` (com seção `## Detailed Implementation Plan` compatível com `/egm:egm-review`)
  - `docs/adr/README.md` e `docs/adr/0001-adopt-egm-and-antigravity.md`
- **Boas práticas de repositório**: `README.md`, `CONTRIBUTING.md`, `.gitignore`, `.editorconfig`, `.github/PULL_REQUEST_TEMPLATE.md`
- **Git inicializado automaticamente**: `git init` na branch configurada, `git add -A` e commit inicial automático quando `user.name` e `user.email` estiverem configurados.

## Detalhamento arquivo a arquivo dos artefatos gerados

Ao executar `new-agentic-ai <project-name>`, são criados **69 arquivos** dentro da nova pasta `<project-name>/` (**14 arquivos** renderizados a partir dos templates em `internal/scaffold/templates/` e **55 arquivos** do bundle do plugin EGM extraídos de `internal/egm/bundle/`), além do diretório `.git/` inicializado automaticamente.

### 1. Raiz do projeto e boas práticas de repositório

| Arquivo | Descrição |
| :--- | :--- |
| `AGENTS.md` | Diretrizes canônicas de engenharia para qualquer agente de IA: fluxo spec-first do EGM (`/egm:egm-brainstorm`, `/egm:egm-draft`, `/egm:egm-review`, `/egm:egm-resolve`, `/egm:egm-lite`, `/egm:egm-drift-report`), regra de não escrever código durante o draft, princípios de qualidade (corretude, ausência de duplicação, funções pequenas, YAGNI, integridade de documentação), portões de verificação pós-edição e higiene/segurança (segredos, revisão humana e orçamento de contexto). Renderizado com o nome e a descrição do projeto. |
| `GEMINI.md` | Instruções específicas para o harness **Google Antigravity** (`agy`, App e IDE): referencia o plugin em `.agents/plugins/egm/`, a skill de contexto do projeto, o hook inicial em `.agents/hooks.json`, as regras de delegação paralela de revisores Goldfish com `invoke_subagent` (sem aninhar via `egm-synthesizer` no `agy` e com orquestração sequencial no `/egm:egm-bootstrap`) e a orientação para manter artefatos intermediários fora do histórico final. |
| `README.md` | Documentação inicial do novo repositório gerado, com nome e descrição do projeto, quickstart via `agy`, tabela resumida dos comandos EGM, árvore da estrutura criada e comando de validação estrita do plugin (`agy plugin validate --strict .agents/plugins/egm`). |
| `CONTRIBUTING.md` | Guia de contribuição alinhado ao fluxo EGM: define o caminho completo para mudanças não triviais (brainstorm, spec, revisão Goldfish, resolução e registro no `SITEMAP.md`), o atalho via `/egm:egm-lite` para mudanças pequenas, a exigência de verificação após a edição final e o princípio de responsabilidade humana em cada commit e PR. |
| `.gitignore` | Ignora pastas locais de rascunho de IA (`.dev/`, `scratch/`), traz linhas comentadas opcionais para relatórios efêmeros do EGM na raiz (`concepts_brief.md`, `design_draft.md`, `*_report.md`, `*_DRIFT_REPORT.md`), bloqueia arquivos de segredos (`.env`, `.env.*`, exceto `.env.example`), metadados de sistema/editores (`.DS_Store`, `Thumbs.db`, `*.swp`, `.idea/`, `.vscode/*`) e saídas comuns de build/cobertura (`bin/`, `dist/`, `build/`, `coverage/`, `*.log`, `*.out`). |
| `.editorconfig` | Padroniza codificação `utf-8`, quebra de linha `lf`, nova linha final e remoção de espaços à direita (preservando em `*.md`), usando 2 espaços por padrão, tabs de largura 4 em `*.go`, 4 espaços em `*.py` e tabs em `Makefile`. |
| `.github/PULL_REQUEST_TEMPLATE.md` | Template padrão de Pull Request com seções para resumo, tipo de mudança (correção simples vs. feature com design doc), links obrigatórios para o design doc e ADR aplicáveis, comandos de build/testes/lint executados após a última edição e checklist de responsabilidade humana. |

### 2. Documentação de design e decisões arquiteturais (`docs/`)

| Arquivo | Descrição |
| :--- | :--- |
| `docs/designs/SITEMAP.md` | Índice tabular de todas as especificações de design do projeto (tópico, arquivo, status, data e resumo), já pré-populado com a referência ao `TEMPLATE.md` e a data de geração. |
| `docs/designs/TEMPLATE.md` | Template padrão de especificação EGM com metadados (`Author`, `Status`, `Date`), contexto/problema, metas e não-metas, perguntas em aberto, jornadas críticas (`CUJs`), arquitetura, alternativas consideradas, requisitos não funcionais e a seção obrigatória `## Detailed Implementation Plan` (marcador usado pelo `/egm:egm-review` para separar revisão de alto nível e prontidão de implementação), além de plano de verificação. |
| `docs/adr/README.md` | Guia e índice dos Architecture Decision Records (ADRs), explicando como criar novos registros numerados (`NNNN-short-title.md`) e mantendo a tabela inicial com o ADR `0001`. |
| `docs/adr/0001-adopt-egm-and-antigravity.md` | Primeiro ADR do projeto, datado automaticamente, registrando a decisão de adotar o Google EGM e o Google Antigravity como harness local, junto com seu contexto e trade-offs. |

### 3. Harness Google Antigravity (`.agents/`)

| Arquivo | Descrição |
| :--- | :--- |
| `.agents/hooks.json` | Configuração inicial de hooks de ciclo de vida do Antigravity com o grupo `safety-gate` (`enabled: false` por padrão), associando um hook `PreToolUse` ao comando `run_command` que invoca `./scripts/check-design-gate.sh` com timeout de 10 segundos. |
| `.agents/scripts/check-design-gate.sh` | Script Bash executável (permissão `0755`) que lê o JSON do hook via `stdin`; retorna `{"decision":"ask",...}` quando detecta comandos potencialmente destrutivos (`rm -rf /`, `git push --force`/`-f` ou `mkfs.`) e `{"decision":"allow"}` nos demais casos. |
| `.agents/skills/<slug>-elephant/SKILL.md` | Skill específica do projeto (onde `<slug>` é o nome do projeto normalizado em minúsculas com hífens) que carrega o contexto canônico para sessões Elephant: checklist de leitura (`AGENTS.md`, `GEMINI.md`, `docs/designs/SITEMAP.md`, `docs/adr/README.md` e árvore de diretórios) e convenções de especificação. |

### 4. Plugin Google EGM embarcado (`.agents/plugins/egm/`)

Cópia autocontida do runtime EGM (**55 arquivos**) para execução local e validação via `agy plugin validate --strict .agents/plugins/egm`:

#### Raiz do plugin
- `.agents/plugins/egm/plugin.json`: manifesto do plugin (`name: "egm"`, `version: "0.2.0"`, licença `Apache-2.0`, ícone e metadados de interface/extensão).
- `.agents/plugins/egm/README.md`: documentação geral do plugin EGM com visão do modelo Elephant-Goldfish, exemplos práticos e tabela das skills disponíveis.
- `.agents/plugins/egm/LICENSE`: texto completo da licença Apache 2.0 do plugin.
- `.agents/plugins/egm/assets/icon.svg`: ícone vetorial principal do plugin EGM.

#### Personas de subagentes (`.agents/plugins/egm/agents/`)
- `bootstrap_orchestrator.md` (`egm-bootstrap-orchestrator`): coordena a varredura de subárvores, delegação de workers e compilação de `README.md` por diretório.
- `codebase_details.md` (`egm-codebase-details`): revisor Goldfish somente leitura que compara documentação e planos com a implementação real e oportunidades de reuso no código.
- `comprehension.md` (`egm-comprehension`): revisor Goldfish somente leitura no papel de leitor ingênuo, apontando siglas, termos indefinidos e saltos lógicos.
- `design_critic.md` (`egm-design`): revisor Goldfish somente leitura focado em falhas arquiteturais, escalabilidade, custo operacional e riscos não mitigados.
- `implementation_readiness.md` (`egm-implementation-readiness`): revisor Goldfish somente leitura que verifica se o plano detalhado é executável sem ambiguidades nem decisões pendentes.
- `inventive_catalyst.md` (`egm-inventive-catalyst`): revisor Goldfish somente leitura que aplica princípios TRIZ para identificar e eliminar contradições de sistema.
- `structural.md` (`egm-structural`): revisor Goldfish somente leitura que audita estrutura, simetria, hierarquia de títulos, formatação e aderência a templates.
- `style.md` (`egm-style`): revisor Goldfish somente leitura focado em clareza, precisão, concisão e remoção de linguagem vaga ou promocional.
- `synthesizer.md` (`egm-synthesizer`): orquestrador/compilador intermediário para coordenar revisores Goldfish em paralelo, deduplicar achados e agrupá-los por severidade (`Blocker`, `Major`, `Nit`).
- `zoom_out.md` (`egm-zoom-out`): revisor Goldfish somente leitura focado em simplicidade de alto nível, minimalismo, YAGNI e reuso de infraestrutura existente.

#### Recursos compartilhados e padrões documentais (`.agents/plugins/egm/resources/`)
- `README.md`: índice dos recursos autoritativos carregados pelas skills e personas.
- `execution_instructions.md`: regras compartilhadas de execução do EGM (resolução de caminhos do plugin, protocolo de isolamento Goldfish, entrega *artifact-first*, escrita direta e rigor adversarial).
- `document_standards/feature-spec-standard.md`: critério de qualidade para especificações de funcionalidades antes da implementação.
- `document_standards/heilmeier-standard.md`: critério de qualidade para propostas baseadas no Catecismo de Heilmeier.
- `document_standards/implementation-readiness-standard.md`: critério de qualidade para planos de implementação e listas de tarefas (*Zero-Decision Rule*).
- `document_standards/re-implementation-standard.md`: critério de qualidade para documentar o estado atual do código (*Zero-Assumption Rule*).
- `document_standards/zoom-out-standard.md`: critério de qualidade para avaliações de alto nível, simplicidade e YAGNI.

#### Documentação de referência do plugin (`.agents/plugins/egm/docs/`)
- `index.md`: índice da documentação interna do plugin.
- `getting_started.md`: guia conceitual e passo a passo do fluxo EGM.
- `faq.md`: respostas a dúvidas frequentes sobre o processo e os artefatos produzidos.
- `harnesses.md`: matriz de instalação, capacidades e limites conhecidos por harness.
- `claude.md`: orientações específicas para execução no Claude Code.
- `codex.md`: orientações e pré-checagens para Codex / ChatGPT.
- `assets/readme-header.svg`: banner SVG exibido no `README.md` do plugin.

#### Skills do EGM (`.agents/plugins/egm/skills/`)
Cada uma das **8 skills** abaixo contém `SKILL.md` (instruções executáveis do fluxo), `agents/openai.yaml` (metadados de interface/exibição e cor) e `assets/icon.svg` (ícone SVG da skill), além de arquivos em `references/` quando indicados:
- `egm-brainstorm/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): ideação interativa e validação de requisitos/riscos antes de gerar `concepts_brief.md`.
- `egm-draft/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`, `references/design_doc.md`): transforma o brief ou notas em um documento de design seção por seção usando `references/design_doc.md` como modelo de referência.
- `egm-review/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): executa a revisão Goldfish em 5 fases (`Initial Zoom Out`, `Comprehension`, `Design Critique`, `Intermediate Zoom Out` e `Implementation Readiness`).
- `egm-review-loop/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): loop automatizado de revisão multiagente contra padrões qualitativos e templates estruturais com aplicação de correções aprovadas.
- `egm-resolve/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): processa relatórios de revisão Goldfish e aplica ou negocia correções por checkpoints interativos.
- `egm-bootstrap/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`, `references/templates.md`, `references/worker-return.schema.json`): documenta uma subárvore de código gerando `README.md` por diretório com base nos modelos de `references/templates.md` e no esquema JSON estruturado de retorno de workers em `references/worker-return.schema.json`.
- `egm-drift-report/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): compara documentos de design ou `README.md`s com o código atual e gera o relatório datado `YYYY-MM-DD_DRIFT_REPORT.md`.
- `egm-lite/` (`SKILL.md`, `agents/openai.yaml`, `assets/icon.svg`): protocolo enxuto de 5 etapas para correções pontuais, refatorações isoladas e ajustes rápidos de especificação.

### 5. Repositório Git (`.git/`)

- `.git/`: repositório inicializado via `git init` na branch informada por `--branch` (padrão `main`), com todos os arquivos gerados adicionados à staging area (`git add -A`) e um commit inicial (`chore: initialize project with EGM and Google Antigravity harness`), salvo se `--no-git-commit` for informado ou se `git config user.name`/`user.email` não estiverem configurados.

## Testes

```sh
go test ./...
```
