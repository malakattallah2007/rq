# Binary Format Specification (Version 1)

## 1. Header
The file starts with an 8-byte magic identifier `RQBIN001`, a 2-byte version (1), a 2-byte column count (1–256), and an 8-byte record count. All numeric header values are little-endian.

## 2. Column metadata and types
Each column metadata entry contains a 2-byte name length, a 1-byte type code, and the UTF-8 column name. Type codes: 0 = Int (signed int64), 1 = Float (float64), 2 = String. Names are stored in schema order.

## 3. Fixed-size records
Int and Float values use 8 bytes each. String values are encoded as a 2-byte byte-length followed by a 256-byte storage area. Each record has a fixed width calculated from its column types. Strings are limited to 256 bytes.

## 4. Integrity and validation
A 4-byte IEEE CRC32 checksum is appended after all records, covering the preceding file bytes. The reader validates magic, version, column count and types, metadata, and declared file size before reading records. It reads rows sequentially, returns `io.EOF` only after verifying the checksum, and returns an error on checksum mismatch.

## 5. Limits
Maximum 256 columns and 256 bytes per string. The format stores one type per column, so a CSV column that mixes numbers and text, such as `007`, may behave differently in `.csv` and `.rqb` files.
