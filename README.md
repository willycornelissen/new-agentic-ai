# new-agentic-ai

CLI em Go para criar novos projetos já preparados para desenvolvimento assistido por IA com o **Elephant-Goldfish Model (EGM)** do Google, configurados para o **Google Antigravity** como harness e inicializados com repositório Git.

## Requisitos

- Go 1.23+
- Git
- Google Antigravity CLI (`agy`) para executar os fluxos e validar o plugin EGM (opcional na geração, recomendado no uso)

## Build e Instalação

```sh
go build -o new-agentic-ai .
```

Ou instale diretamente no `GOPATH/bin`:

```sh
go install .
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

## Testes

```sh
go test ./...
```
