# Contributing to gotab

Thank you for your interest in contributing to gotab!

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/gotab.git`
3. Create a feature branch: `git checkout -b feature/my-feature`

## Development Setup

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Run linter
golangci-lint run

# Build
go build -o gotab ./cmd/gotab
```

## Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Ensure `go vet` passes
- Add tests for new features

## Commit Messages

Use clear, descriptive commit messages:
- `feat: add job pause/resume functionality`
- `fix: validate cron schedule before saving`
- `docs: update keyboard shortcuts in README`

## Pull Request Process

1. Update documentation if needed
2. Add tests for new functionality
3. Ensure all tests pass
4. Update CHANGELOG.md if applicable
5. Submit PR with clear description

## Reporting Issues

Please include:
- Go version (`go version`)
- Operating system
- Steps to reproduce
- Expected vs actual behavior
