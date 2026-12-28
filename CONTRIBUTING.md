# Contributing to BarberFlow API

## Branches

- `main` — production-ready code. Deployable at all times. Hotfixes target `main` and release PRs merge into `main`.
- `develop` — integration branch for ordinary feature work. Created from `main` after Phase 01.
- Feature/task branches — branch from `develop` (or `main` for hotfixes), e.g. `chore/3-development-environment`.

## Workflow

1. Create a task branch from the designated base branch.
2. Implement one numbered task per commit, using the exact planned commit subject from task.md.
3. Run the local checks (formatting, vet, build, tests) before committing.
4. Push the branch and verify the remote contains the commit hash.
5. Open a pull request against the target branch when authorized.

## Commit conventions

Commit subjects follow conventional commits, e.g.:

- `chore: initialize Go project`
- `docs: add initial project README`
- `feat(config): implement environment configuration loader`
- `fix(auth): prevent concurrent refresh token reuse`

One meaningful commit per numbered task. Do not bypass hooks, force push, or create placeholder commits.

## Local checks

Before every commit, run:

```
gofmt -l .            # formatting must be clean
go vet ./...          # must pass
go build ./...        # must build
go test ./...         # tests must pass
```

For concurrent work, also run `go test -race ./...`.

## Pull requests

- Include rationale, tests, migration risks, and rollback steps.
- Link to the actual issue.
- Merging, tagging, releasing, and deployment require explicit authorization.
- Review feedback is addressed within scope; never approve on another person's behalf.

## Security

Never commit secrets, credentials, or private keys. `.env` is ignored; use `.env.example` as a template with dummy values only. Report security findings through the project's security policy.
