# Installing Git

Git is required for version control and is used by vstate workflows.

## macOS

Git is included with Xcode Command Line Tools:

```bash
xcode-select --install
```

Or with Homebrew:

```bash
brew install git
```

## Linux (Debian/Ubuntu)

```bash
sudo apt update && sudo apt install -y git
```

## Linux (Fedora/RHEL)

```bash
sudo dnf install -y git
```

## Verify

```bash
git --version
```

## More info

- <https://git-scm.com/downloads>
