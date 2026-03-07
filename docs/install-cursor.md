# Installing Cursor

Cursor is required for `vstate run` to execute agent commands.

## macOS

Download from the official website:

1. Go to <https://cursor.com/download>
2. Download the `.dmg` for macOS.
3. Open the `.dmg` and drag Cursor to Applications.
4. Open Cursor, then enable the CLI: **Cursor → Install 'cursor' command in PATH** (from the command palette: `Shell Command: Install 'cursor' command`).

Or with Homebrew:

```bash
brew install --cask cursor
```

After installing, open Cursor at least once and install the CLI command from the command palette.

## Linux

Download the AppImage from <https://cursor.com/download>.

```bash
chmod +x cursor-*.AppImage
sudo mv cursor-*.AppImage /usr/local/bin/cursor
```

Or follow the instructions on the download page for your distribution.

## Verify

```bash
cursor --version
```

If this prints a version number, Cursor CLI is ready.

## More info

- <https://cursor.com>
- <https://docs.cursor.com>
