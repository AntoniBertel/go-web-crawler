# go-web-scrapper

Go-based web crawler capable of exploring sites behind friendly rate limits, respecting domain constraints, and parsing discovered links. Profiling hooks and command-line tooling make it easy to inspect performance or run targeted crawls.

## Features

- Concurrency-aware crawler with adjustable request rate and depth limits.
- Robots.txt and sitemap support to keep crawls polite.
- Structured logging plus optional Pyroscope profiling endpoint.
- Modular packages for fetching, filtering, parsing, and tracking URLs.

## Getting Started

```bash
go build ./...
./go-web-scrapper
```

Configuration lives in `config.yaml`; update the `start_url`, depth, and concurrency limits before running.

To run inside Docker:

```bash
docker build -t go-web-scrapper .
docker run --rm go-web-scrapper
```

## Development

- Format: `gofmt -w .`
- Tests: `go test ./...`
- Clean caches/binaries: `go clean -cache -testcache -modcache`

### Pyroscope Profiling

Launch the bundled Pyroscope container for profiling:

```bash
docker build -f Dockerfile.pyroscope -t go-web-scrapper-pyroscope .
docker run --rm -p 4040:4040 go-web-scrapper-pyroscope
```

Then run the crawler; it will publish profiles to `http://localhost:4040`.
