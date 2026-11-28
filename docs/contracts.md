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