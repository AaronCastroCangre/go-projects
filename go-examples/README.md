# Go Examples

A comprehensive collection of Go examples covering language fundamentals, intermediate concepts, advanced features, and design patterns.

## Structure

```
go-examples/
├── 01-basics/          # Language fundamentals
├── 02-intermediate/    # Intermediate concepts
├── 03-advanced/        # Advanced features
└── 04-design-patterns/ # Common design patterns
```

## 01-basics

| Topic | Description |
|-------|-------------|
| [01-variables](01-basics/01-variables/) | var, const, :=, iota, zero values, type inference |
| [02-data-types](01-basics/02-data-types/) | int, float, string, bool, rune, byte, type conversion |
| [03-functions](01-basics/03-functions/) | Multiple returns, variadic, closures, defer, methods |
| [04-control-flow](01-basics/04-control-flow/) | if/else, switch, for loops, range, labeled statements |
| [05-arrays-slices](01-basics/05-arrays-slices/) | Arrays, slices, append, copy, slicing, capacity |
| [06-maps](01-basics/06-maps/) | Creation, operations, iteration, sync.Map |
| [07-structs](01-basics/07-structs/) | Definition, embedding, methods, JSON tags |
| [08-pointers](01-basics/08-pointers/) | &, *, pointer receivers, nil handling |

## 02-intermediate

| Topic | Description |
|-------|-------------|
| [01-interfaces](02-intermediate/01-interfaces/) | Implicit implementation, type assertions, composition |
| [02-error-handling](02-intermediate/02-error-handling/) | error type, custom errors, wrapping, panic/recover |
| [03-goroutines](02-intermediate/03-goroutines/) | WaitGroup, Mutex, RWMutex, atomic, sync.Once |
| [04-channels](02-intermediate/04-channels/) | Buffered/unbuffered, closing, fan-in/fan-out |
| [05-select](02-intermediate/05-select/) | Multiple channels, default, timeouts, rate limiting |
| [06-context](02-intermediate/06-context/) | Cancellation, timeouts, values, propagation |
| [07-testing](02-intermediate/07-testing/) | Table tests, subtests, mocking, benchmarks, fuzzing |

## 03-advanced

| Topic | Description |
|-------|-------------|
| [01-generics](03-advanced/01-generics/) | Type parameters, constraints, generic types |
| [02-reflection](03-advanced/02-reflection/) | TypeOf, ValueOf, struct inspection, dynamic calls |
| [03-unsafe](03-advanced/03-unsafe/) | Sizeof, pointer conversion, memory layout |
| [04-cgo](03-advanced/04-cgo/) | Calling C code, type conversion, memory management |

## 04-design-patterns

### Creational Patterns

| Pattern | Description |
|---------|-------------|
| [singleton](04-design-patterns/creational/singleton/) | Thread-safe single instance using sync.Once |
| [factory](04-design-patterns/creational/factory/) | Object creation without exposing logic |
| [abstract-factory](04-design-patterns/creational/abstract-factory/) | Families of related objects |
| [builder](04-design-patterns/creational/builder/) | Step-by-step complex object construction |
| [prototype](04-design-patterns/creational/prototype/) | Clone existing objects |

### Structural Patterns

| Pattern | Description |
|---------|-------------|
| [adapter](04-design-patterns/structural/adapter/) | Convert interface to another |
| [decorator](04-design-patterns/structural/decorator/) | Add behavior dynamically |
| [facade](04-design-patterns/structural/facade/) | Simplified interface to complex subsystem |
| [composite](04-design-patterns/structural/composite/) | Tree structures, uniform treatment |
| [proxy](04-design-patterns/structural/proxy/) | Placeholder for another object |

### Behavioral Patterns

| Pattern | Description |
|---------|-------------|
| [observer](04-design-patterns/behavioral/observer/) | Publish-subscribe pattern |
| [strategy](04-design-patterns/behavioral/strategy/) | Interchangeable algorithms |
| [command](04-design-patterns/behavioral/command/) | Encapsulate requests as objects |
| [iterator](04-design-patterns/behavioral/iterator/) | Sequential access without exposing structure |
| [state](04-design-patterns/behavioral/state/) | Behavior changes with state |
| [middleware](04-design-patterns/behavioral/middleware/) | Go-idiomatic chain of handlers |

## Running Examples

### Run a specific example

```bash
cd go-examples/01-basics/01-variables
go run main.go
```

### Run tests for a specific example

```bash
cd go-examples/01-basics/01-variables
go test -v
```

### Run all tests

```bash
cd go-examples
go test ./...
```

### Run benchmarks

```bash
cd go-examples/04-design-patterns/creational/singleton
go test -bench=.
```

## Requirements

- Go 1.21 or later (for generics support)
- CGO enabled for 03-advanced/04-cgo examples

## File Structure

Each example folder contains:
- `main.go` - Implementation with detailed comments
- `main_test.go` - Unit tests and benchmarks

## Learning Path

1. **Start with Basics**: Begin with variables, data types, and functions
2. **Master Control Flow**: Understand loops, conditionals, and ranges
3. **Learn Data Structures**: Arrays, slices, maps, and structs
4. **Understand Pointers**: Memory management and receivers
5. **Explore Interfaces**: Go's approach to polymorphism
6. **Handle Errors**: Idiomatic error handling in Go
7. **Embrace Concurrency**: Goroutines, channels, and synchronization
8. **Advanced Topics**: Generics, reflection, and unsafe operations
9. **Apply Patterns**: Design patterns implemented in Go

## Testing Philosophy

All examples include tests that demonstrate:
- Basic functionality verification
- Edge cases and error conditions
- Benchmarks for performance-critical code
- Table-driven tests for multiple scenarios
