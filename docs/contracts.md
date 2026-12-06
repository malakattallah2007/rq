# Contracts

## CLI
rq <file> --select a,b --where "..." --format table|csv|json

## Condition syntax
Operators: = != < > <= >=
Logic: AND OR NOT ( )
Strings: 'single quotes'

## JSON output
{"columns":["name"],"rows":[["Ahmed"],["Omar"]],"error":null}

## Exit codes
0 success
1 file or data error
2 condition error

## Errors
Printed to stderr

## Reader
Next() returns io.EOF after the last row
Empty --select means all columns

## Errors while running
Unknown column in --where, bad operator, bad literal or syntax error: exit code 2, before any row is read.
Unknown column in --select: exit code 1.
A number compared with text (age > 20 when age is "abc"): the query stops, exit code 1:
error: row 2, column "age": type mismatch ...