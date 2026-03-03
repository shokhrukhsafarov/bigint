# BigInt

A Go library for arbitrary-precision integer arithmetic — for numbers too large to fit in standard integer types.

Numbers are stored and manipulated as strings, using digit-by-digit algorithms with carry/borrow handling.

## Features

- Addition, subtraction, multiplication, division
- Absolute value
- Input validation

## Usage

```go
a := bigint.NewInt("4354556")
b := bigint.NewInt("87")
result := bigint.Divide(a, b)
```

## Structure

```
├── models/     - BigInt struct
├── bigint/     - Core arithmetic operations
└── cmd/        - Example usage
```
