# Error Handling

This document describes how `rq` reports errors. The messages and exit codes below were checked by running the real CLI.

## 1. How errors are reported

- Errors are printed to **stderr** as one line that starts with `error: `.
- **stdout** only holds results (table, CSV or JSON).
- The exit code tells the caller what kind of problem happened.

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | File or data problem, unknown column in `--select`, unknown `--format`, type mismatch while reading rows |
| 2 | Problem in the `--where` condition: syntax error, unknown column, bad operator or bad value. Found before any row is read |

A caller (for example the GUI) must check the exit code first. If it is not 0, show stderr and ignore stdout.

## 2. Examples (real output)

| Command | stderr | Exit |
|---|---|---|
| `rq` (no arguments) | `usage: rq <file> --select cols --where cond --format table\|csv\|json` | 1 |
| `rq nofile.csv` | `error: cannot open CSV file: open nofile.csv: no such file or directory` | 1 |
| `rq x.txt` | `error: unsupported file type ".txt"` | 1 |
| empty CSV file | `error: empty CSV file: header is missing` | 1 |
| row with too few columns | `error: wrong number of columns at line 3: expected 2, got 1` | 1 |
| `--format xml` | `error: unknown format "xml" (use table, csv or json)` | 1 |
| `--select name,nope` | `error: unknown column "nope" in select` | 1 |
| `age > 20` and a row has `abc` | `error: row 2, column "age": type mismatch: cannot compare String with Int` | 1 |
| truncated binary file | `error: bad file size: expected 2140 bytes, found 100` | 1 |
| damaged binary file | `error: CRC32 checksum mismatch` | 1 |
| `--where "age >"` | `error: expected value after > at character 5` | 2 |
| `--where "city = 'Cairo"` | `error: unclosed quote at character 7` | 2 |
| `--where "city = Cairo"` | `error: string values must be quoted at character 7` | 2 |
| `--where "age ~ 5"` | `error: unexpected character ~ at character 4` | 2 |
| `--where "salary > 5"` | `error: unknown column "salary" in condition` | 2 |

## 3. Where errors come from

| Module | What it reports |
|---|---|
| `cmd/rq` | Usage, unsupported file type, unknown format. Chooses the exit code |
| `internal/reader` | CSV: open errors, empty file, wrong column count with the line number, malformed quotes with the line number. Binary: bad magic, bad version, bad column count or type, bad file size, CRC mismatch |
| `internal/parser` | Syntax errors with the character position |
| `internal/eval` | `ColumnError` (unknown column, in `condition` or `select`), `ValueError` (bad operator or literal), `RowError` (a row that cannot be evaluated: row number and column name) |
| `internal/schema` | `ErrEmpty`, `ErrSyntax`, `ErrRange`, `ErrTypeMismatch`, `ErrBadOp`. Test them with `errors.Is` |
| `internal/output` | Unknown format, and a row whose length does not match the header |

## 4. Rules

- Errors are returned as values. Bad input must never cause a panic.
- Errors are wrapped with `%w`, so `errors.Is` and `errors.As` still work. For example a `RowError` wraps `schema.ErrTypeMismatch`.
- A message says where the problem is when it is known: a line number (CSV), a row number and column (evaluator) or a character position (parser).
- Everything that can be checked without data is checked before the first row is read (`eval.Prepare`): columns, operators and literals.
- The three parts that read untrusted input (parser, CSV reader, binary reader) are fuzz-tested (`internal/parser/parser_fuzz_test.go` and `internal/reader/reader_fuzz_test.go`).

## 5. Known limitations

- **JSON output can be incomplete when an error stops the query.** JSON is written while rows are read, so stdout can hold the start of the JSON, then the error appears on stderr, and the exit code is not 0. The `"error"` field of the JSON is always `null`.
- **Table and CSV output** is held until the end, so for normal sizes nothing is printed when an error stops the query.
- **A damaged binary file is detected at the end.** The CRC-32 is at the end of the file, so rows can already have been read before the mismatch is reported (with `--format json` they are already on stdout). A query that stops early does not see the error.
- **A number compared with text** (`age > 20` when age is `abc`) stops the query. Rows are not skipped.
- The same query can give a different result on a `.csv` and a `.rqb` file when a column mixes numbers and text (for example `007`), because the binary format stores one type per column.
