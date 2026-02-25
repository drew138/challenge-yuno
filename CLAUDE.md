# Project Guidelines

## Language & Tooling

- **Language:** Go
- Use `go fmt` and `go vet` before committing.
- Follow [Effective Go](https://go.dev/doc/effective_go) conventions.

## Architecture: Clean Architecture

The codebase follows **Clean Architecture**. Code is organized into four layers, each in its own package directory:

```
domain/           # Entities, value objects, domain errors
usecase/          # Application business rules (interactors)
interface/        # Handlers, controllers, presenters (delivery layer)
infrastructure/   # Database, HTTP clients, external services, frameworks
```

### Dependency Rule

Dependencies always point **inward**:

```
infrastructure → interface → usecase → domain
```

- `domain` has **zero** external imports — pure Go only.
- `usecase` depends only on `domain`.
- `interface` depends on `usecase` and `domain`.
- `infrastructure` implements interfaces defined by inner layers.

## SOLID Principles

### Single Responsibility (S)

Each struct and function does **one thing**. If a struct handles both business logic and persistence, split it.

### Open/Closed (O)

Extend behavior through new implementations of interfaces, not by modifying existing code. Use composition over inheritance.

### Liskov Substitution (L)

Any implementation of an interface must be fully substitutable. Never add preconditions or weaken postconditions in a concrete type.

### Interface Segregation (I)

Keep interfaces small — one to three methods. Prefer multiple focused interfaces over one large one.

### Dependency Inversion (D)

High-level packages (`usecase`, `domain`) must not import low-level packages (`infrastructure`). Both depend on abstractions (interfaces).

## Go-Specific Conventions

- **Interfaces are defined by consumers**, not providers. A `usecase` package defines the repository interface it needs; `infrastructure` implements it.
- **Accept interfaces, return structs.** Function signatures should depend on behavior (interfaces), but constructors return concrete types.
- **Errors are values.** Return `error` as the last return value. Use sentinel errors or custom error types defined in `domain` for business errors.
- **No `init()` functions.** Wire dependencies explicitly in `main` or a composition root.
- **Constructor pattern:** Use `NewXxx(deps) *Xxx` constructors that receive dependencies as interface parameters.
