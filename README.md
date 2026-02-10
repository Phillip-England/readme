# README Server

A tiny CLI that renders a `README.md` to HTML using Goldmark, applies the Dracula theme, and serves it over HTTP. It reads the file once at startup and serves a single page at `/`.

## Requirements

- Go 1.20+ (or any recent Go version)

## Install

```bash
go build -o readme-server .
```

## Usage

```bash
./readme-server -file README.md -addr :8080
```

Then open `http://localhost:8080/` for the Dracula-styled output.

### Flags

- `-file` Path to the markdown file to render (default: `README.md`)
- `-addr` Address to listen on (default: `:8080`)

## Notes

- The README is rendered once at startup. Restart the server to reflect file changes.
- Code blocks are syntax highlighted with the Dracula theme.
- Only the root path `/` is served.

## License

MIT
