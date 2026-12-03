# Role 4: Schema (strict conversion and comparison)

Project 70 - Record Filter Query Tool (rq). Status: PR #22 (open, CI green).

## 1. What it does

`internal/schema` has the types shared by every module (`Type`, `Column`, `Value`, `Row`, written by Role 1 in `schema.go`, **not changed**) and, added by Role 4:

- strict conversion from text to a `Value` (`convert.go`)
- comparison of two values with `= != < > <= >=` (`compare.go`)
- unit tests (`schema_test.go`)

The evaluator (Role 6) uses it to answer "is `age > 20` true for this row?". The parser (Role 5) uses it to check operators and to turn the literal in `--where` into a `Value`.

| Item | Location |
|---|---|
| Conversion | `internal/schema/convert.go` |
| Comparison | `internal/schema/compare.go` |
| Tests (11 test functions, 98.9% coverage) | `internal/schema/schema_test.go` |

No external libraries. Only `strconv`, `math`, `strings` and `errors`.

## 2. Types (unchanged, from schema.go)

```go
type Type int // Int, Float, String
type Column struct { Name string; Type Type }
type Value struct { Type Type; I int64; F float64; S string }
type Row []Value
```

`Value.S` always holds the **original text**, so `01012345678` is printed exactly as written.

## 3. Functions

| Function | Behavior |
|---|---|
| `ParseInt(s) (int64, error)` | Base 10, strict. `+5` and `007` are accepted. |
| `ParseFloat(s) (float64, error)` | Digits, sign, dot and exponent only. Rejects NaN, Inf, infinity, hex floats, underscores. |
| `Convert(text, type) (Value, error)` | Builds a Value of the given type and keeps the original text in `S`. A `String` accepts any text, even empty. |
| `Infer(text) Value` | Int if it is a valid int64, else Float if it is a valid finite decimal, else String. Never fails. |
| `IntValue(i)`, `FloatValue(f)`, `StringValue(s)` | Shortcuts to build a Value (mainly for tests). |
| `ParseOp(s) (Op, error)` | Accepts only `= != < > <= >=`. Anything else returns `ErrBadOp`. |
| `Compare(a, b) (int, error)` | Returns -1, 0 or +1. |
| `Matches(a, op, b) (bool, error)` | Is `a op b` true? This is what the evaluator calls for each Compare node. |

Operator constants: `OpEq OpNe OpLt OpGt OpLe OpGe`.

## 4. Errors

Use `errors.Is(err, schema.ErrX)`.

| Error | When |
|---|---|
| `ErrEmpty` | Empty text converted to Int or Float |
| `ErrSyntax` | Not a number, extra spaces, NaN/Inf/infinity, hex, `1e5` as Int |
| `ErrRange` | Number does not fit (for example `9223372036854775808` as Int, `1e999` as Float) |
| `ErrTypeMismatch` | A number compared with text using `< > <= >=`; unknown type; NaN |
| `ErrBadOp` | Operator is not one of the six |

## 5. Comparison rules

| Case | Result |
|---|---|
| Int with Int | Exact int64 comparison |
| Int with Float | Both as float64 (`20` equals `20.0`) |
| String with String | Byte comparison, case sensitive (`cairo` is not `Cairo`) |
| Number with String using `=` or `!=` | Compares the original text `S` (so `"abc" = 20` is false) |
| Number with String using `< > <= >=` | `ErrTypeMismatch` |

Important: always compare using the **Value's own Type**, not the column's type. The CSV reader reports every column as String, but each Value has its own type.

**Open decision (Role 6):** when `ErrTypeMismatch` is returned (for example `age > 20` and age is `abc` or empty), the evaluator decides: skip the row, or stop with exit code 1. The final rule goes into `docs/contracts.md` through Role 1.

## 6. Notes for Role 5 (Parser)

- Operators: pass the operator text to `schema.ParseOp(text)`, or store `schema.Op` in the Compare node. Only `= != < > <= >=` are valid; there is no `==` and no `<>`.
- Literals: if the literal was written in quotes (`'Cairo'`), build `schema.StringValue(text)`. If it was written without quotes (`20`, `95.5`, `-5`), use `schema.Infer(text)`. The lexer must keep the minus sign and the dot as part of the number.
- Keep the literal's original text. `Infer` and `Convert` keep it in `Value.S`.
- An unquoted word such as `Cairo` becomes a String with `Infer`. Whether the parser allows unquoted words is Role 5's decision.
- Syntax errors (exit code 2) belong to the parser. The schema package only reports `ErrBadOp` for a bad operator text.

## 7. Notes for Role 6 (Evaluator)

- For each Compare node: look up the row's Value, then call `schema.Matches(rowValue, op, literalValue)`.
- Handle the `error` result (see the open decision above).
- AND, OR and NOT are the evaluator's job; this package only compares two values.

## 8. Edge cases handled

| Case | Result |
|---|---|
| `9223372036854775807` and `-9223372036854775808` as Int | Accepted |
| `9223372036854775808` as Int | `ErrRange` |
| `9223372036854775808` with `Infer` | Float (too big for int64, still a number) |
| `1e999` as Float | `ErrRange` |
| Empty text as Int or Float | `ErrEmpty` |
| Empty text with `Infer` | String with empty text |
| Leading or trailing spaces (`" 5"`) | `ErrSyntax`; `Infer` gives String |
| `+5`, `007` as Int | Accepted, original text kept |
| `1e5` | Float (not Int) |
| `NaN`, `Inf`, `infinity`, `0x1p-2`, `1_000` | Rejected as numbers; `Infer` gives String |
| `20` compared with `20.0` | Equal |
| `"abc"` compared with `20` using `=`, `!=` | False, true (text comparison) |
| `"abc"` compared with `20` using `>` | `ErrTypeMismatch` |
| Unknown operator | `ErrBadOp` |

## 9. Testing

Run: `go test -race ./internal/schema/`

| Test | What it proves |
|---|---|
| TestParseInt | 20 cases: limits, overflow, empty, spaces, `+5`, `007`, hex, decimals |
| TestParseFloat | 20 cases: exponent, overflow, NaN/Inf/infinity, hex, spaces |
| TestConvertKeepsOriginalText | `S` is never changed (`01012345678`, `+5`, `10.50`) |
| TestConvertErrorsAndValues | Values and errors of `Convert`, including an unknown type |
| TestInfer | Int, Float or String chosen correctly |
| TestParseOp | The six operators pass; others fail |
| TestCompare | Int, Float, String, mixed Int and Float, case, mismatch, NaN |
| TestMatchesEveryOperator | All six operators on Int, Float and String (a<b, a=b, a>b) |
| TestMatchesNumberVersusText | `"abc"` against `20` with every operator |
| TestMatchesBadOperator | Unknown operator |
| TestProjectExample | `age > 20 AND city = 'Cairo'` keeps Ahmed and Omar only |

## 10. Reasons for the design

| Decision | Reason |
|---|---|
| Strict conversion | A wrong value must be an error, never silently a wrong number |
| Original text kept in `S` | Leading zeros and formats like `10.50` are printed unchanged |
| NaN and Inf are not numbers | Same rule as the CSV reader; a name like "Nan" must stay text |
| Int with Int compared as int64 | No precision loss for big integers |
| Number with text: `=` by text, ordering is an error | `=` still has a clear meaning; `<` and `>` do not |
| Case sensitive strings | Simple, predictable, same on every machine |
| Own error values (`errors.Is`) | Other modules can react to a specific problem |

## 11. Known limitations

- Int with Float is compared as float64, so integers above 2^53 can lose precision in that mixed case.
- A CSV column can mix types across rows, while a binary file has one type per column (see the Role 3 notes). The same query can behave differently on `.csv` and `.rqb` when a column is mixed. The comparison rule above is the single rule both formats follow once a Value exists.
- Strings are compared as bytes, not by locale or Unicode rules.
- `Infer` follows the same idea as the CSV reader's conversion but is a separate function; the CSV reader was not changed.

## 12. Report section (Role 4)

**Schema design.** The schema package defines the shared Value type and adds strict conversion and comparison on top of it. Conversion rejects empty text, extra spaces, NaN, Inf, hexadecimal numbers and numbers that do not fit, and it always keeps the original text so output is identical to the input. Comparison follows one rule set: integers are compared exactly, mixed numbers as floating point, strings byte by byte, and a number against text is compared by its text for equality and rejected for ordering. The evaluator receives a clear error value and decides what to do with the row.

**Testing.** Table-driven tests cover every type and operator, overflow, empty values, `+5`, `1e5`, NaN, Int against Float, and number against text, with 98.9% statement coverage, and run with the race detector in CI.
