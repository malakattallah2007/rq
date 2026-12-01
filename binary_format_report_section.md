# File Format Specification: The RQB Binary Table

*Report section for Role 3: Binary Format and Reader*

## 1. Purpose and position in the pipeline

The tool reads tabular data from two sources: CSV text (Role 2) and a custom binary format (this section). Both readers sit behind **one row-by-row interface** (`src/reader.h`), so the schema, parser, evaluator and CLI never need to know which format they are reading.

```
 students.csv ──► [ CSV reader  (Role 2) ] ──┐
                                             ├─► same interface ─► schema ─► evaluator ─► output
 students.rqb ──► [ Binary reader (Role 3)] ─┘
        ▲
        └── csv2bin (Role 3): CSV ─► binary, so the team can create test files
```

The binary format exists because it can be read faster and more safely than text: there is no quote parsing, every record has the same size, and the whole file can be checked for damage.

## 2. Shared reader interface (what Role 3 hands to the others)

The binary reader obeys exactly the contract of the CSV reader, so the rest of the tool is format-independent.

| CSV reader requirement (Role 2) | How the binary reader meets it |
|---|---|
| Streaming: reads one row at a time, never loads the file | Reads exactly one fixed-size record per call into one reusable buffer. Memory use depends on the number of columns and the string widths, not on the number of rows. |
| Returns a row as an array of strings, or a clear error | `rq_reader_next()` returns `RQ_ROW` with `const char *const *fields`, `RQ_EOF`, or `RQ_FAIL` with an `RqError`. Integers and floats are converted to text. |
| First row is the header | The first row returned is the column names, as in a CSV file. Data rows follow. |
| Reports the line number of an invalid row | Errors carry a line number (header = 1, record *k* = line *k*+1), the record number and the byte offset. The same logical row has the same line number in both formats. |
| Detects wrong column counts | Not possible by construction: every record has exactly the declared columns. A record that is damaged is rejected with a precise reason. |
| Errors are clear and do not crash | Every failure has a status code (`BAD_MAGIC`, `CORRUPT_HEADER`, `BAD_FILE_SIZE`, `CORRUPT_RECORD`, `CHECKSUM`, ...) and a readable message. After a failure the reader keeps returning the same failure. |

```c
RqReader *rq_open_file(const char *path, RqError *err);   // picks CSV or binary
RqNext    rq_reader_next(RqReader *r, const char *const **fields,
                         size_t *count, RqError *err);    // RQ_ROW / RQ_EOF / RQ_FAIL
void      rq_reader_close(RqReader *r);
const RqType *rq_reader_types(const RqReader *r);         // NULL for CSV, declared types for binary
```

The strings in `fields` are valid until the next call. Role 4 can use `rq_reader_types()` to take the declared column types of a binary file, and infer or parse types from text for CSV.

## 3. File layout

All multi-byte integers are **little-endian** and are encoded byte by byte, so a file is identical on every platform. Floats are IEEE-754 doubles.

```
 offset
   0  ┌──────────────────────────────────────────────────────────┐
      │ magic          8 bytes   89 52 51 42 0D 0A 1A 0A         │
   8  │ version        2 bytes   1                               │
  10  │ flags          2 bytes   0 (reserved)                    │
  12  │ column_count   4 bytes                                   │
  16  │ record_count   8 bytes                                   │  FIXED HEADER
  24  │ record_size    4 bytes   bytes per record                │  40 bytes
  28  │ header_size    4 bytes   offset of the first record      │
  32  │ data_crc32     4 bytes   CRC-32 of all record bytes      │
  36  │ header_crc32   4 bytes   CRC-32 of the header            │
  40  ├──────────────────────────────────────────────────────────┤
      │ column descriptor 1                                      │
      │   type 1 | aux 1 | width 2 | name_length 2 | name bytes  │  COLUMN
      │ column descriptor 2 ...                                  │  DESCRIPTORS
      │ column descriptor N                                      │  (variable)
  header_size ├──────────────────────────────────────────────────┤
      │ record 1   (exactly record_size bytes)                   │
      │ record 2                                                 │  RECORDS
      │ ...                                                      │  (fixed size)
      │ record record_count                                      │
      └──────────────────────────────────────────────────────────┘
  file_size = header_size + record_count × record_size   (checked exactly)
```

**Column descriptor**

| Field | Size | Meaning |
|---|---|---|
| type | 1 | 0 = int, 1 = float, 2 = string |
| aux | 1 | float only: `0xFF` = shortest exact text, `0..15` = fixed number of decimals. Must be 0 for int and string. |
| width | 2 | int and float: always 8. String: maximum length in bytes, 1 to 65535. |
| name_length | 2 | 1 to 255 |
| name | name_length | column name bytes (no NUL, no terminator stored; names must be unique) |

**Record layout.** Values follow in column order with no separators:

| Type | Bytes | Encoding |
|---|---|---|
| int | 8 | two's-complement signed 64-bit |
| float | 8 | IEEE-754 binary64 |
| string | 2 + width | 2-byte length, then the bytes, padded with zeros up to `width` |

**Limits:** 1 to 1024 columns, record size up to 16 MiB, string width up to 65535 bytes.

### Worked example

`students.csv` (4 rows; columns `name`, `age`, `city`) becomes a 157-byte file. This is the real output of `csv2bin`:

```
0000000  89 52 51 42 0d 0a 1a 0a | 01 00 | 00 00 | 03 00 00 00      magic | version | flags | 3 columns
0000016  04 00 00 00 00 00 00 00 | 16 00 00 00 | 45 00 00 00        4 records | record_size 22 | header_size 69
0000032  d4 a7 c7 56 | aa 08 68 87                                   data_crc32 | header_crc32
0000040  02 00 05 00 04 00 "name"                                    string, width 5, name_length 4
0000050  00 00 08 00 03 00 "age"                                     int, width 8, name_length 3
0000059  02 00 05 00 04 00 "city"                                    string, width 5, name_length 4
0000069  05 00 "Ahmed" | 16 00 00 00 00 00 00 00 | 05 00 "Cairo"      record 1: "Ahmed", 22, "Cairo"
0000091  04 00 "Sara\0" | 13 00 ...                                  record 2: "Sara" (padding), 19, ...
```

Sizes: header = 40 + (6+4) + (6+3) + (6+4) = 69 bytes. Record = (2+5) + 8 + (2+5) = 22 bytes. File = 69 + 4 × 22 = 157 bytes.

## 4. Reasons for the design

| Decision | Reason |
|---|---|
| **8-byte magic `89 'R' 'Q' 'B' 0D 0A 1A 0A`** | Identifies the format reliably. The non-ASCII first byte stops it being mistaken for text; the CR-LF, Ctrl-Z and LF bytes make it obvious when a text-mode transfer has damaged the file (the same approach PNG uses). |
| **Version field** | Lets a future format change be rejected cleanly instead of being misread. |
| **Fixed-size records** | Record *k* is at a known offset, so reading is one `fread` per row with no parsing. The file size can be checked against the header before reading any data. |
| **Strings padded to a per-column width** | Keeps records fixed-size. The width is the longest value found in the CSV, so little space is wasted. |
| **`record_size` stored although it can be computed** | A deliberate redundancy. The reader recomputes it from the columns and compares, which catches inconsistent headers. |
| **`header_size` stored** | The data offset is explicit, and bounds the header before it is read, so a damaged size cannot cause a huge allocation. |
| **Two CRC-32 checksums** | The header checksum rejects any damaged header before its fields are trusted. The data checksum is checked while streaming (no second pass): when the last record has been read, a mismatch is reported instead of end-of-file. CRC-32 detects every single-byte error. |
| **Explicit little-endian, byte-by-byte encoding** | Files are portable and the code does not depend on the machine's byte order or struct padding. |
| **Float `aux` field (shortest or fixed decimals)** | Makes the round trip *lossless as text*. A CSV value `10.50` is stored as a double and printed back as `10.50`, not `10.5`. |
| **Only 3 types (int, float, string)** | Matches the project's schema (Role 4). Keeping the type set small keeps the reader simple and fully testable. |
| **Writer uses a temporary file, then renames** | A failed or interrupted conversion never leaves a half-written file under the final name. |

## 5. Validation: how corrupted files are rejected safely

The reader validates in this order and stops at the first problem. Nothing is allocated from an untrusted size before that size has been checked against a limit.

1. **Magic** (and "file too small"): foreign or damaged files give `BAD_MAGIC`.
2. **Version**: anything other than 1 gives `UNSUPPORTED_VERSION`.
3. **Header size**: must be at least 40, at most the format maximum, and no larger than the file.
4. **Header checksum**: any changed header byte gives `CORRUPT_HEADER`.
5. **Header fields**: flags = 0, 1 to 1024 columns, record size in range, every descriptor valid (type, aux, width, name length, no NUL in names, unique names), descriptors fill the header exactly, and the stored record size equals the size computed from the columns.
6. **File size**: must equal `header_size + record_count × record_size` exactly. It is checked with division, so a huge `record_count` cannot overflow. Truncated files and files with extra bytes give `BAD_FILE_SIZE` with a message that says which.
7. **Each record, while reading**: string length ≤ width, no NUL inside a string, padding is zero, floats are finite. A bad record gives `CORRUPT_RECORD` with the record number, line and byte offset.
8. **Data checksum, at the end**: gives `CHECKSUM`.

After any failure the reader returns the same failure on every later call and never returns a partly decoded row.

## 6. The converter: `csv2bin`

```
csv2bin [--types t1,t2,...] INPUT.csv OUTPUT.rqb
```

It makes **two streaming passes** over the CSV (memory does not depend on the file size): pass 1 chooses each column's type and string width; pass 2 writes the records.

**Type inference** is chosen so that the binary file gives *exactly the same text* as the CSV:

| Type | Chosen when |
|---|---|
| int | every value is a canonical 64-bit integer (`0`, `-12`; not `007`, `+5`, `-0`) |
| float | every value prints back to identical text from its stored double (`3.5`, `10.50`, `1200000`); the number of decimals is recorded |
| string | anything else, including any column with an empty value, or a number written in a non-canonical way such as `007` or `1e5` |

`--types string,int,float` forces the types. Values are then converted strictly (an invalid value is an error that names the line) and printed in canonical form (`007` in an int column reads back as `7`).

The converter reuses the CSV reader's error reporting, so a ragged row reports its line number exactly as the CSV reader does. It also refuses to overwrite its own input, and refuses a binary file as input.

## 7. Testing and results (Role 3 part)

Run with `make test`, `make test-asan` (AddressSanitizer + UBSan) and `make test-valgrind`. The code compiles with `-Wall -Wextra -Wpedantic -Werror`.

| Test | What it proves | Result |
|---|---|---|
| CRC and number helpers | CRC-32 standard check value; little-endian encoding; int and float parsing edge cases; 2000 random doubles print back to exactly the same value | pass |
| File layout | Header fields, 157-byte size, descriptors and first record match the specification | pass |
| Round trip, 22 data sets | CSV → binary → read gives rows identical to reading the CSV directly (quotes, commas, escaped quotes, multi-line fields, CRLF, blank lines, empty fields, BOM, UTF-8, int64 limits, overflow, `007`, floats with uneven decimals, header-only, one column, mixed) | pass |
| Large file | 100 000 rows converted and compared row by row, streaming | pass |
| Truncation | The 157-byte file cut at **every** length from 0 to 156 is always rejected | pass |
| Bit flips | **Every byte** of the file changed with 4 different masks (628 mutations) is always detected | pass |
| Crafted headers | 26 hand-made header mutations with a repaired checksum are each rejected with the expected error code | pass |
| Corrupt records | Bad string length, non-zero padding, NUL in a string, NaN and infinity, flipped integer byte (caught by the data checksum, failure is sticky) | pass |
| Size attacks | Extra bytes, `record_count` too small, too large, and `2^64-1` / `2^63` (overflow) | pass |
| Converter errors | Missing file, empty file, ragged row (line number), duplicate or empty header names, unterminated quote, NUL byte, 70 000-byte value, 1025 columns, same input/output file, binary input; no output or `.tmp` file is left behind | pass |
| CSV reader stand-in | Quotes, escapes, CRLF, blank lines, BOM; column-count and quote errors report the right line | pass |
| Sanitizers | Whole suite under AddressSanitizer + UBSan, and under Valgrind with full leak check | 0 errors, 0 leaks |

Total: **2463 checks, 0 failed** (identical in the plain, AddressSanitizer and Valgrind builds).

Sample damaged files for Role 9 are produced by `tools/make_samples.sh` into `data/samples/`. Example results from `rqdump`:

| File | Result |
|---|---|
| `students.rqb` | read normally |
| `students_truncated.rqb` | `BAD_FILE_SIZE`: header declares 4 records but the file holds only 3 complete record(s) |
| `students_extra_bytes.rqb` | `BAD_FILE_SIZE`: extra bytes after the last record |
| `students_bad_magic.rqb` | `BAD_MAGIC`: not an RQB binary table |
| `students_header_flip.rqb` | `CORRUPT_HEADER`: header checksum mismatch |
| `students_data_flip.rqb` | `CHECKSUM`: data checksum mismatch |
| `empty.rqb` | `BAD_FILE_SIZE`: file is 0 bytes, smaller than the 40-byte header |

## 8. Known limitations

- **Data errors that no record check can see** (for example one flipped bit inside an integer) are found only when the reader reaches the end of the file, through the data checksum. A query that stops early will not see them. `rqdump --quiet FILE` or `rq_bin_verify()` checks a whole file.
- Rows are therefore delivered *before* a data-checksum failure is reported at the end. A caller that needs all-or-nothing behaviour should verify first.
- The format stores no empty (NULL) values for numbers. A column with any empty value is stored as a string.
- Strings are limited to 65535 bytes, and are not checked for valid UTF-8 (they are stored as given).
- Text conversion assumes the C locale (the tools never call `setlocale`).
- Files must be seekable regular files (not pipes), because the file size is checked first.
- The CSV reader used by `csv2bin` and by the tests (`src/csv_reader.c`) is a compact stand-in that follows the Role 2 feature list. It is replaced by Role 2's reader without any other change, as long as `rq_csv_open()` keeps its signature.

## 9. How the others use this work

| Role | What they need |
|---|---|
| 1 (CLI) | `rq_open_file(path, &err)` then `rq_reader_next()` in a loop. Optional later: a `--format` flag. |
| 2 (CSV reader) | Replace `src/csv_reader.c`; keep `rq_csv_open()` and the contract in `src/reader.h`. |
| 4 (Schema) | For binary files `rq_reader_types()` gives the declared types. Values arrive as canonical text that parses back exactly. |
| 7 (Errors) | `RqError` and `RqStatus` in `src/rq_common.h` are minimal stand-ins; map them to the shared error module. |
| 9 (Testing) | `make test` for unit tests; `tools/make_samples.sh` for damaged files; `build/rqdump` and `build/csv2bin` for integration tests. |
