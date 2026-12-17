# rq

`rq` is a command-line tool written in Go. It reads a table from a CSV file or from our own binary format (`.rqb`), filters rows with a condition, selects columns, and prints the result as a table, CSV or JSON.

```
rq testdata/students.csv --select name --where "age > 20 AND city = 'Cairo'"
```

```
name
Ahmed
Omar
```

## Pipeline

```
reader -> parser -> eval (Prepare + Run) -> output
```

| Package | What it does |
|---|---|
| `internal/schema` | Column types, value conversion, type inference, comparison |
| `internal/reader` | Reads CSV (`NewCSV`) and binary (`NewBinary`) files; `WriteBinary` |
| `internal/parser` | Lexer, recursive descent parser, AST |
| `internal/eval` | Validates the query (`Prepare`) and runs it (`Run`) with projection |
| `internal/output` | Table, CSV and JSON writers |
| `cmd/rq` | The command-line tool |
| `cmd/csv2bin` | Converts a CSV file to `.rqb` |
| `cmd/rqgui` | Optional Python/Tkinter GUI that runs `rq` |

## Build

Requires Go.

```
go build -o bin/rq ./cmd/rq
go build -o bin/csv2bin ./cmd/csv2bin
```

On Windows the output files should be `bin\rq.exe` and `bin\csv2bin.exe`.

## Usage

```
rq <file> [--select col1,col2] [--where "<condition>"] [--format table|csv|json]
```

- `<file>` is a `.csv` or `.rqb` file. It must come first, before the options.
- `--select` chooses the columns to print, separated by commas with no spaces (`name,city`).
- `--where` keeps only the rows that match the condition.
- `--format` chooses the output format (table, CSV or JSON).

### Condition syntax

- Operators: `=` `!=` `<` `<=` `>` `>=`
- Logic: `AND` `OR` `NOT` (uppercase) and parentheses
- Text values must be quoted: `city = 'Cairo'`
- Numbers are not quoted (negative numbers are allowed): `age > 20`
- Precedence: `NOT` > `AND` > `OR`
- Syntax errors include the character position.

Examples:

```
rq testdata/students.csv --where "age > 20"
rq testdata/students.csv --select name,city --where "NOT (city = 'Cairo') OR age >= 22"
rq testdata/students.csv --where "age > 20" --format json
```

### Number vs text

`=` and `!=` compare the original text. `<` `>` `<=` `>=` need numbers: if a value in the column is not a number, the query stops with a type mismatch error that shows the row number and column name.

### JSON output

```
{"columns":["name"],"rows":[["Ahmed"],["Omar"]],"error":null}
```

All values are strings.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | OK |
| 1 | File/data error, unknown column in `--select`, or type mismatch while running |
| 2 | Condition error: syntax error, unknown column in `--where`, bad operator or literal (found before any row is read) |

Errors are printed to stderr as `error: ...`.

## Binary format (`.rqb`)

Convert a CSV file:

```
csv2bin -in students.csv -out students.rqb
```

Layout: magic `RQBIN001`, version 1, column count (2 bytes), row count (8 bytes), column metadata (name length 2 bytes, type 1 byte, name), then fixed-size records, then one CRC-32 at the end.

- Type codes: `0` = Int, `1` = Float, `2` = String
- Int and Float take 8 bytes; String takes a 2-byte length plus 256 bytes
- Limits: 256 columns, 256-byte strings

Full details: [docs/binary-format.md](docs/binary-format.md).

## Known limitations

- The CSV reader reports every column as String, while `.rqb` stores one type per column. A column such as `007` can therefore behave differently in `.csv` and `.rqb`.
- Maximum 256 columns and 256 bytes per text value in `.rqb`.
- Type mismatch stops the query; there is no CLI option to skip bad rows.

## GUI

`cmd/rqgui/gui.py` is an optional Python/Tkinter front end for the `rq` command-line tool.

It executes the Go source code directly using `go run ./cmd/rq` instead of relying on a precompiled executable.

This approach avoids executable-blocking issues on Windows and allows the GUI to run without internet access, provided Go and all required dependencies are already available locally.

Run the GUI from the project root:

```bash
python cmd/rqgui/gui.py
```

**Requirements:**
- Python installed.
- Go installed and available in PATH.
- Project dependencies available locally.

The GUI supports file selection, column selection, filtering conditions, displaying query results, and error handling.

## Tests

```
go vet ./...
go test -race ./...
```

`tests/integration_test.go` builds the real CLI and runs it. CI (GitHub Actions) runs `go build`, `go vet` and `go test -race` on every pull request.

## Team and workflow

Each team member works on one role in a branch named `feature/roleN-name`, opens a Pull Request, and merges after CI is green and one approval. See `docs/` for the reports of each role.
