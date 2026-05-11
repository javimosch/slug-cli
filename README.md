# slug-cli

Generate URL-friendly slugs from text. Converts any text to lowercase, strips special characters, replaces spaces with hyphens.

## Installation

### From GitHub Releases

```bash
curl -LO https://github.com/javimosch/slug-cli/releases/latest/download/slug-cli-linux-amd64
chmod +x slug-cli-linux-amd64
sudo mv slug-cli-linux-amd64 /usr/local/bin/slug-cli
```

### Build from source

```bash
git clone https://github.com/javimosch/slug-cli.git
cd slug-cli
go build -o slug-cli .
sudo mv slug-cli /usr/local/bin/
```

## Usage

```bash
$ slug-cli "Hello World! This is a Test"
hello-world-this-is-a-test
```

## License

MIT — Copyright (c) 2025 Javier Leandro Arancibia

---

This tool is a plugin for [supercli](https://github.com/javimosch/supercli) — an AI-friendly, config-driven dynamic CLI platform.
