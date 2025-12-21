# AGENTS.md - Development Guidelines for Messaging App

## Build/Lint/Test Commands
- **Build**: `go build .`
- **Run**: `go run main.go`
- **Format**: `gofmt -w .`
- **Vet**: `go vet ./...`
- **Mod tidy**: `go mod tidy`
- **Run tests**: `go test ./...` (all) or `go test -run TestName ./path/to/package` (single)
- **Coverage**: `go test -cover ./...`

## Code Style Guidelines
- Use `gofmt` formatting and `go vet` checks
- Functions: short, single responsibility, early error returns
- Imports: stdlib → third-party → local (blank lines between groups)
- Naming: Exported=PascallCase, unexported=camelCase, JSON tags=camelCase
- Struct tags: `json:"field" gorm:"column" validate:"rules"`
- Error handling: wrap with `fmt.Errorf("context: %v", err)`, log with `log.Println()`, generic client messages
- Validation: `Validate() error` method using go-playground/validator
- Database: GORM with context, transactions for multi-ops
- Auth: bcrypt hashing, JWT tokens, middleware validation
- API: RESTful, consistent JSON responses, proper HTTP codes</content>
<parameter name="filePath">AGENTS.md