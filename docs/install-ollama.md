# Installing Ollama

Ollama is required for `vstate agent` to run local LLM models.

## macOS

With Homebrew:

```bash
brew install ollama
```

## Linux

```bash
curl -fsSL https://ollama.com/install.sh | sudo sh
```

## Pull the default model

After installing Ollama, pull the model used by `vstate agent`:

```bash
ollama pull deepseek-r1:32b
```

## Verify

```bash
ollama --version
ollama list
```

## More info

- <https://ollama.com>
- <https://ollama.com/library/deepseek-r1>
