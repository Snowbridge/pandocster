# Pandocster

Pandocster is a CLI helper around [pandoc](https://pandoc.org/) workflows. It builds a single document (PDF, HTML, and
other formats) from a tree of Markdown files with minimal configuration.

## Quick start

```bash
pandocster init ./my-doc          # scaffold a new project directory
cd my-doc
pandocster check                  # verify pandoc & Lua versions
pandocster build src/ --to docx   # build a Word document
```

The resulting DOCX (or other format) is written in the current directory; the default output name is derived from the
current working directory unless you pass `--file-name`.

## Documentation

Why the tool exists, how the system is shaped, and the command contract live in `documentation/`:

- [Documentation map](documentation/README.md)
- [Product intent](documentation/product-intent/README.md) (Russian)
- [Command and platform contract](documentation/specifications/README.md) (Russian)

## Installation

Install Pandocster with **pipx** so the tool runs in an isolated environment and the `pandocster` command is available globally:

```bash
pipx install pandocster
```

From a local clone:

```bash
pipx install .
```

You must have **pandoc** (and its built-in Lua engine) installed separately. Run `pandocster check` to verify versions.

- **Windows**: `winget install JohnMacFarlane.Pandoc`
- **Debian**: `sudo apt install pandoc.`
- **RHEL**: `# dnf install pandoc.`
- **Arch**: `pacman -S pandoc.`

And there are more ways to install, please refer to official documentation [https://pandoc.org/installing.html](https://pandoc.org/installing.html).

## Requirements

- Python ≥3.10
- pandoc ≥3.8.3 with Lua ≥5.4

## Development

### 1. Create and activate a virtual environment

```bash
python -m venv .venv
source .venv/Scripts/activate   # Windows (Git Bash)
source .venv/bin/activate     # macOS / Linux
```

### 2. Install the project in editable mode with dev dependencies

```bash
pip install -e ".[dev]"
```

The `-e` flag makes changes in `src/` immediately available without reinstalling.

### 3. Run the test suite

```bash
pytest
```

### 4. Verify the CLI works

```bash
pandocster --help
pandocster check
pandocster init ./test-doc                # scaffold a new project in ./test-doc
pandocster init ./test-doc --force        # re-initialize even if directory is not empty
pandocster init ./test-doc --agents       # write or replace only the agent instructions
pandocster config show
pandocster config create
pandocster config create --force          # overwrite without prompting
pandocster config create --global         # write ~/.config/pandocster/config.yaml
pandocster config create --global --force # overwrite global config
pandocster build src/ --to docx           # full build (prepare + pandoc)
pandocster build src/ --to docx --prepared # skip prepare, use src as-is
```
