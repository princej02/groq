# groq

A small Go CLI tool for reading and transforming CSV files. Built as a learning project to explore Go packages, command-line arguments, CSV parsing, and table output formatting.

## What it does

- Reads a `.csv` file from disk
- Selects specific columns with `--col` / `-c`
- Limits rows with `--limit` / `-l`
- Filters rows with `--filter <column> <value>` / `-f`
- Outputs results as a plain table by default
- Supports pretty print with `--pretty` / `-p`
- Supports Markdown output with `--markdown` / `-m`
- Supports CSV output with `--csv`
- Supports explicit output format with `--output <format>` / `-o`

## Example usage

```bash
# Default table output
go run ./cmd/groq data.csv

# Select specific columns
go run ./cmd/groq data.csv --col Name,Age

# Limit the number of rows
go run ./cmd/groq data.csv --limit 3

# Filter rows by exact match
go run ./cmd/groq data.csv --filter City NYC

# Pretty-printed table
go run ./cmd/groq data.csv --pretty

# Markdown table output
go run ./cmd/groq data.csv --markdown

# CSV output
go run ./cmd/groq data.csv --csv

# Explicit output format
go run ./cmd/groq data.csv --output pretty
```

## Supported output formats

- `table` (default)
- `pretty`
- `markdown`
- `csv`

## Supported filter syntax

- `--filter <column> <value>`

This performs exact, case-insensitive matching on the chosen column's values.

## Project structure

- `cmd/groq/main.go` — CLI entrypoint, argument parsing, and operation orchestration
- `cmd/groq/data.csv` — sample CSV data
- `internal/csv/reader.go` — reads CSV files and validates the file extension
- `internal/csv/transform/select.go` — selects columns from CSV rows
- `internal/csv/transform/filter.go` — filters rows by column values
- `internal/csv/transform/limit.go` — limits the number of rows
- `internal/csv/transform/transform_test.go` — unit tests for core transform logic
- `internal/cli/parser.go` — command-line argument parsing and validation
- `internal/cli/parser_test.go` — tests for CLI parsing behavior
- `internal/output/table.go` — terminal table and Markdown rendering helpers

## Go setup

This project uses Go modules and targets Go `1.26.2`.

```bash
go env
```

## Learning goals

This project is a compact demonstration of:

- building a CLI with Go
- parsing command-line arguments
- reading CSV input
- creating reusable internal packages
- formatting terminal output
- writing unit tests for parser and transformations

## License

This repository is intended as a personal learning project.
