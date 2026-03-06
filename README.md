# vstate

Framework/CLI em Go para aplicar o padrão **Versioned State** em projetos com humanos e LLMs.

## Primeiros comandos

```bash
# Inicializa configuração na raiz com backend local
go run ./cmd/vstate init

# Executa fluxo assistido (gera prompt para agente)
go run ./cmd/vstate run --task TAREFA-001 --context core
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
  mode: interactive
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
