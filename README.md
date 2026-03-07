# vstate

Framework/CLI em Go para aplicar o padrão **Versioned State** em projetos com humanos e LLMs.

## Primeiros comandos

```bash
# Inicializa configuração na raiz com backend local
go run ./cmd/vstate init

# Limpa um projeto vstate ja inicializado
go run ./cmd/vstate clear project

# Inicializa em outro diretório de destino
go run ./cmd/vstate init --target ../meu-projeto
# atalho
go run ./cmd/vstate init -t ../meu-projeto

# Executa fluxo assistido (gera prompt para agente)
go run ./cmd/vstate run --task TAREFA-001 --context core

# Executa apontando para outro diretorio de projeto vstate
go run ./cmd/vstate run --target ../meu-projeto --task TAREFA-001 --context core
# atalho
go run ./cmd/vstate run -t ../meu-projeto --task TAREFA-001 --context core

# Executa sem task/context (modo autodiscovery via instructions/config.md)
go run ./cmd/vstate run
```

Ao executar `vstate init`, o projeto recebe:

- `vstate.yaml` na raiz
- `instructions/` aparente na raiz
- `.vstate/scripts/rules/` com rules base do vstate
- `.vstate/scripts/skills/` com skills iniciais
- `.vstate/state/*` para armazenamento local de estado

Se o projeto ja estiver inicializado, `vstate init` retorna erro e sugere:

```bash
vstate clear project --target <diretorio>
```

## Arquivo de configuração

O `init` cria `vstate.yaml` (sem ponto) na raiz do projeto.

Exemplo:

```yaml
version: 1
project:
  name: meu-projeto
runtime:
  provider: cursor
paths:
  instructions_dir: instructions
  rules_dir: .vstate/scripts/rules
  skills_dir: .vstate/scripts/skills
storage:
  backend: local
  local:
    base_dir: .vstate
  s3:
    bucket: ""
    prefix: ""
    region: ""
    endpoint: ""
    path_style: false
```

## Backends de storage

- `local` (default): cria estrutura em `.vstate/`
- `s3`: já suportado no arquivo de configuração (integração de leitura/escrita será próxima etapa)

## Skills criadas pelo init

O `init` cria skills base em `.vstate/scripts/skills/`:

- `vstate-explore`: exploracao de contexto/estado com subagent `explore`
- `vstate-implement`: implementacao de delta com subagent `generalPurpose`
- `vstate-validate`: validacao com subagent `shell`

## Rules templates

- As rules de exemplo ficam versionadas no projeto em `assets/rules/` (em ingles e agnosticas de tecnologia).
- Durante o `init`, elas sao copiadas para `paths.rules_dir` (default: `.vstate/scripts/rules`).
- O `instructions/config.md` e gerado com referencia explicita para leitura dessas rules em ordem.

## Runtime contexts

- Context markdowns do protocolo vstate ficam em `assets/contexts/general/`.
- Eles nao sao copiados no `init`.
- Eles sao inseridos no prompt somente quando `vstate run` e executado.
- O `run` tambem injeta o conteudo de `instructions/config.md` em runtime.
- `--task` e `--context` sao opcionais; quando ausentes, o agente segue apenas `config.md`.
- O `run` executa diretamente `cursor agent` com o prompt montado automaticamente.
