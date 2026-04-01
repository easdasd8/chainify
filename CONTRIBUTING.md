# Contributing to Chainify

Thank you for your interest in contributing to Chainify! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Areas We Need Help](#areas-we-need-help)

---

## Code of Conduct

- Be respectful and inclusive in all interactions
- Focus on constructive feedback
- Welcome newcomers and help them learn
- Keep discussions professional and on-topic

---

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/YOUR_USERNAME/chainify.git
   cd chainify
   ```
3. **Add upstream remote**:
   ```bash
   git remote add upstream https://github.com/ORIGINAL_OWNER/chainify.git
   ```
4. **Create a branch** for your work:
   ```bash
   git checkout -b feature/your-feature-name
   ```

---

## Development Setup

### Prerequisites

- Go 1.19 or higher
- Node.js and npm (for Wails frontend)
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Tor (optional, for testing Tor integration)

### Building from Source

```bash
# Install dependencies
go mod tidy

# Run in development mode
wails dev

# Build production binary
wails build
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/chain/...
```

---

## Coding Standards

### Go Code Style

We follow standard Go conventions:

- **Formatting**: Use `gofmt` or `goimports` (required)
- **Naming**: 
  - Exported names use PascalCase
  - Unexported names use camelCase
  - Constants use PascalCase with meaningful names
- **Comments**: 
  - All exported functions must have GoDoc comments
  - Comments should explain "why", not "what"
  - Use `//` for regular comments, `///` for GoDoc

Example:
```go
// NewChainManager creates a new chain manager instance.
// It loads existing chains from the provided configuration.
// Returns an error if configuration is invalid.
func NewChainManager(cfgMgr *config.ConfigManager) (*ChainManager, error) {
    // ...
}
```

### Error Handling

- Always check errors explicitly
- Wrap errors with context using `fmt.Errorf("context: %w", err)`
- Don't ignore errors (use `_` only when absolutely necessary)

Example:
```go
conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
if err != nil {
    return fmt.Errorf("failed to connect to %s: %w", addr, err)
}
```

### Concurrency

- Use context for cancellation and timeouts
- Protect shared state with mutexes
- Document goroutine lifecycle clearly
- Avoid goroutine leaks

Example:
```go
func (s *Server) Start(ctx context.Context) error {
    go func() {
        <-ctx.Done()
        s.cleanup()
    }()
    // ...
}
```

### Configuration

- Validate configuration on load
- Provide sensible defaults
- Never hardcode secrets
- Document all config fields

---

## Commit Guidelines

### Commit Message Format

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Types

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding tests
- `chore`: Maintenance tasks

### Examples

```
feat(chain): add automatic failover with bypass support

Implemented bypass logic for failed nodes in proxy chains.
Nodes are skipped for 5 minutes after 3 consecutive failures.

Closes #42
```

```
fix(tor): handle missing tor executable gracefully

Added proper error message when tor binary is not found.
Previously would panic with nil pointer dereference.
```

```
docs(readme): update installation instructions for macOS

Added Homebrew installation method for Tor dependency.
```

---

## Pull Request Process

### Before Submitting

1. **Update documentation** if adding/changing features
2. **Add tests** for new functionality
3. **Run linters**:
   ```bash
   go vet ./...
   golint ./...
   ```
4. **Ensure tests pass**:
   ```bash
   go test -race ./...
   ```
5. **Rebase on latest main**:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

### PR Description Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Tests added/updated
- [ ] Manual testing performed

## Checklist
- [ ] Code follows project standards
- [ ] Documentation updated
- [ ] No new warnings introduced
```

### Review Process

1. Maintainer reviews code within 5 business days
2. Address review feedback promptly
3. Once approved, PR will be merged
4. CI/CD pipeline runs automatically

---

## Areas We Need Help

### High Priority

1. **Protocol Implementations**
   - VLESS protocol (needs XTLS library integration)
   - VMess protocol (needs V2Ray library)
   - Reality protocol (needs Xray-core integration)
   - Trojan protocol (needs full TLS handling)

2. **VPN Mode Completion**
   - Packet parsing (TCP/UDP extraction)
   - Upstream proxy tunneling
   - DNS leak prevention

3. **Testing**
   - Unit tests for all packages
   - Integration tests for full workflows
   - Cross-platform testing (Windows, macOS, Linux)

### Medium Priority

4. **Frontend Development**
   - Complete GUI for all backend features
   - Real-time status updates
   - Traffic visualization

5. **Documentation**
   - User guides and tutorials
   - API documentation
   - Translation to other languages

6. **Security**
   - Security audit assistance
   - Penetration testing
   - Hardening recommendations

### Good First Issues

Look for issues labeled:
- `good first issue` - Suitable for newcomers
- `help wanted` - Need community help
- `documentation` - Writing/editing tasks

---

## Questions?

- **General questions**: Open a GitHub Discussion
- **Bug reports**: Use GitHub Issues
- **Security issues**: Follow SECURITY.md process
- **Chat**: Check if project has Discord/Slack/Telegram

---

## License

By contributing, you agree that your contributions will be licensed under the MIT License (same as the project).

---

**Thank you for contributing to Chainify!** 🚀
