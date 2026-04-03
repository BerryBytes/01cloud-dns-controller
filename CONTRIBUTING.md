# Contributing

Thanks for your interest in contributing to 01cloud DNS Controller.

## How to report bugs

1. Search existing issues first.
2. Open a new issue using the **Bug Report** template.
3. Include:
	- expected behavior
	- actual behavior
	- reproduction steps
	- logs/error output
	- environment details (Kubernetes version, Go version, provider)

## How to suggest features

1. Search existing issues/discussions for similar ideas.
2. Open an issue using the **Feature Request** template.
3. Explain:
	- problem statement
	- proposed solution
	- alternatives considered
	- potential impact

## Development setup

### Prerequisites

- Go 1.21+
- Git
- Access to a Kubernetes cluster (local or remote)

### Setup steps

1. Fork and clone the repository.
2. Create a branch from `main`.
3. Install dependencies:

	```bash
	go mod tidy
	```

4. Build:

	```bash
	go build -o 01cloud-dns-controller .
	```

5. Configure environment:

	```bash
	cp .env.sample .env
	# fill in provider credentials
	```

## Branch naming conventions

Use descriptive, lowercase branch names:

- `feature/<short-description>`
- `fix/<short-description>`
- `chore/<short-description>`
- `docs/<short-description>`

Examples:

- `feature/cloudflare-retry`
- `fix/aws-zone-validation`

## Pull request process

1. Keep PRs focused and reasonably small.
2. Rebase on latest `main` before opening PR.
3. Use the PR template and fill all sections.
4. Ensure CI passes.
5. Address review comments promptly.
6. Squash merge is preferred unless maintainers request otherwise.

## Coding standards

- Follow idiomatic Go style.
- Run formatting before commit:

  ```bash
  gofmt -w .
  ```

- Keep functions small and readable.
- Prefer clear error handling with actionable messages.
- Avoid hardcoding secrets or provider-specific private values.
- Update documentation (`README.md`, examples) when behavior/config changes.

## Commit message style

Recommended format:

`<type>: <short summary>`

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`

Example:

`fix: handle nil Cloudflare client in delete flow`

## Code of Conduct

By participating in this project, you agree to follow [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
