# rq Project Demo

## 1. Open Project Directory

```powershell
cd C:\dev\rq
```

## 2. Check Go Installation

```powershell
go version
```

## 3. Run CLI – CSV File

```powershell
go run ./cmd/rq testdata/students.csv
```

## 4. Select Specific Columns

```powershell
go run ./cmd/rq testdata/students.csv --select name,age
```

## 5. Filter Rows

```powershell
go run ./cmd/rq testdata/students.csv --where "age > 20"
```

## 6. Combine Selection and Filtering

```powershell
go run ./cmd/rq testdata/students.csv --select name --where "age > 20 AND city = 'Cairo'"
```

Expected output:

```text
name
Ahmed
Omar
```

## 7. JSON Output

```powershell
go run ./cmd/rq testdata/students.csv --select name --where "age > 20" --format json
```

## 8. Run GUI

```powershell
python .\cmd\rqgui\gui.py
```

## 9. Convert CSV to Binary Format

```powershell
go run ./cmd/csv2bin -in testdata/students.csv -out testdata/students.rqb
```

## 10. Run CLI Using Binary File

```powershell
go run ./cmd/rq testdata/students.rqb
```

## 11. Run Tests

```powershell
go vet ./...
go test -race ./...
```

## 12. Build Executables (Optional)

```powershell
go build -o bin/rq.exe ./cmd/rq
go build -o bin/csv2bin.exe ./cmd/csv2bin
```

## Requirements

- Go installed and available in PATH.
- Python installed.
- Required Go dependencies available locally.
- No internet connection required when dependencies are already available locally.

## Test Results

- CLI execution: Passed
- CSV reading: Passed
- Column selection: Passed
- Filtering: Passed
- JSON output: Passed
- GUI execution: Passed
- Binary file reading: Passed
- Go build: Passed

Note:
Some generated executables were blocked by
Windows Smart App Control, including the CSV-to-binary
converter and some automated test binaries.
